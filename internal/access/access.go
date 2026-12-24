// Package access manages the users and roles inside ClickHouse itself, as
// opposed to the people who sign in to Sangam (see package identity).
package access

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/http"
	"slices"
	"strings"

	"github.com/Hvij/Sangam/internal/clusters"
	"github.com/Hvij/Sangam/internal/platform/httpx"
	"github.com/Hvij/Sangam/internal/platform/mcpx"
)

// Service reads and changes ClickHouse access entities.
type Service struct{ Clusters *clusters.Service }

// User is a ClickHouse user.
type User struct {
	Name    string   `ch:"name" json:"name"`
	Storage string   `ch:"storage" json:"storage"`
	Auth    []string `ch:"auth" json:"auth"`
	Roles   []string `ch:"roles" json:"roles"`
	Grants  []string `ch:"grants" json:"grants"` // given directly, not through a role
	// ReadOnly users come from a config file, or are the one Sangam uses.
	ReadOnly bool `ch:"read_only" json:"read_only"`
}

// Role is a ClickHouse role.
type Role struct {
	Name     string   `ch:"name" json:"name"`
	Grants   []string `ch:"grants" json:"grants"`
	Members  []string `ch:"members" json:"members"`
	ReadOnly bool     `ch:"read_only" json:"read_only"`
}

// Access is every user and role on a cluster.
type Access struct {
	Users []User `json:"users"`
	Roles []Role `json:"roles"`
}

func grantsBy(column string) string {
	return `(select ` + column + ` as who, groupArray(concat(if(is_partial_revoke, 'except ', ''), access_type::String, ' on ', ifNull(database, '*'), '.', ifNull(table, '*'),
			if(column is null, '', concat(' (', column, ')')))) as list
		from system.grants where ` + column + ` is not null group by who)`
}

// List returns the users and roles of the server Sangam connects to.
func (s *Service) List(ctx context.Context, c *clusters.Conn) (*Access, error) {
	users, err := clusters.Select[User](ctx, c, `
		select u.name as name, u.storage as storage, arrayMap(x -> x::String, u.auth_type::Array(String)) as auth, r.list as roles, g.list as grants,
			u.storage in ('users_xml', 'users.xml') or u.name = currentUser() as read_only
		from system.users as u
		left join (select user_name as who, arraySort(groupArray(granted_role_name)) as list from system.role_grants where user_name is not null group by who) as r on r.who = u.name
		left join `+grantsBy("user_name")+` as g on g.who = u.name
		order by name`)
	if err != nil {
		return nil, err
	}
	roles, err := clusters.Select[Role](ctx, c, `
		select o.name as name, g.list as grants, m.list as members, o.storage in ('users_xml', 'users.xml') as read_only
		from system.roles as o
		left join `+grantsBy("role_name")+` as g on g.who = o.name
		left join (select granted_role_name as who, arraySort(groupArray(ifNull(user_name, role_name))) as list from system.role_grants group by who) as m on m.who = o.name
		order by name`)
	return &Access{users, roles}, err
}

func checkIdent(name, what string) (string, error) {
	name = strings.TrimSpace(name)
	if name == "" || len(name) > 100 || strings.ContainsAny(name, "`'\"\\\n") {
		return "", httpx.Errorf(http.StatusBadRequest, "Give the %s a name of 1 to 100 characters without quotes.", what)
	}
	return name, nil
}

func idents(names []string) string {
	quoted := make([]string, len(names))
	for i, n := range names {
		quoted[i] = clusters.Ident(n)
	}
	return strings.Join(quoted, ", ")
}

// identified returns a new password and its IDENTIFIED clause. Only the hash is
// sent, so the password never reaches ClickHouse's query log.
func identified() (password, clause string) {
	password = rand.Text()
	sum := sha256.Sum256([]byte(password))
	return password, " identified with sha256_hash by '" + hex.EncodeToString(sum[:]) + "'"
}

func (s *Service) editable(ctx context.Context, c *clusters.Conn, name string) (*User, error) {
	all, err := s.List(ctx, c)
	if err != nil {
		return nil, err
	}
	i := slices.IndexFunc(all.Users, func(u User) bool { return u.Name == name })
	if i < 0 {
		return nil, httpx.Errorf(http.StatusNotFound, "ClickHouse has no user named %s.", name)
	}
	if all.Users[i].ReadOnly {
		return nil, httpx.Errorf(http.StatusConflict, "%s cannot be changed here: it is defined in a server config file, or is the user Sangam connects with.", name)
	}
	return &all.Users[i], nil
}

func exec(ctx context.Context, c *clusters.Conn, sql string) error {
	return clusters.Explain(c.Exec(ctx, sql))
}

// CreateUser adds a user who holds the given roles and returns their password.
func (s *Service) CreateUser(ctx context.Context, c *clusters.Conn, name string, roles []string) (string, error) {
	password, clause := identified()
	user := clusters.Ident(name)
	if err := exec(ctx, c, `create user `+user+c.OnCluster()+clause); err != nil {
		return "", err
	}
	if len(roles) > 0 {
		if err := exec(ctx, c, `grant`+c.OnCluster()+` `+idents(roles)+` to `+user); err != nil {
			// A user without the roles that were asked for is a trap: undo it.
			if undo := exec(context.WithoutCancel(ctx), c, `drop user if exists `+user+c.OnCluster()); undo != nil {
				return "", fmt.Errorf("%w. The user was created without roles and could not be removed", err)
			}
			return "", err
		}
	}
	return password, nil
}

// SetRoles makes the user hold exactly the given roles.
func (s *Service) SetRoles(ctx context.Context, c *clusters.Conn, name string, roles []string) error {
	u, err := s.editable(ctx, c, name)
	if err != nil {
		return err
	}
	var add, remove []string
	for _, r := range roles {
		if !slices.Contains(u.Roles, r) {
			add = append(add, r)
		}
	}
	for _, r := range u.Roles {
		if !slices.Contains(roles, r) {
			remove = append(remove, r)
		}
	}
	user := clusters.Ident(name)
	if len(add) > 0 {
		if err := exec(ctx, c, `grant`+c.OnCluster()+` `+idents(add)+` to `+user); err != nil {
			return err
		}
	}
	if len(remove) > 0 {
		if err := exec(ctx, c, `revoke`+c.OnCluster()+` `+idents(remove)+` from `+user); err != nil {
			return err
		}
	}
	// A role that is granted but not default does nothing until SET ROLE.
	return exec(ctx, c, `alter user `+user+c.OnCluster()+` default role all`)
}

// presets are the privileges a new role can start with.
var presets = map[string]string{
	"read":   "select",
	"write":  "select, insert",
	"manage": "select, insert, alter, create table, create view, create dictionary, drop table, drop view, drop dictionary, truncate, optimize",
}

// CreateRole adds a role with one preset on the given databases.
func (s *Service) CreateRole(ctx context.Context, c *clusters.Conn, name, preset string, databases []string) error {
	privileges, ok := presets[preset]
	if !ok {
		return httpx.Errorf(http.StatusBadRequest, "Choose what the role may do: read, write or manage.")
	}
	if len(databases) == 0 {
		return httpx.Errorf(http.StatusBadRequest, "Choose at least one database for the role.")
	}
	role := clusters.Ident(name)
	if err := exec(ctx, c, `create role `+role+c.OnCluster()); err != nil {
		return err
	}
	for _, db := range databases {
		if err := exec(ctx, c, `grant`+c.OnCluster()+` `+privileges+` on `+clusters.Ident(db)+`.* to `+role); err != nil {
			exec(context.WithoutCancel(ctx), c, `drop role if exists `+role+c.OnCluster())
			return err
		}
	}
	return nil
}

// Routes registers the module's endpoints.
func (s *Service) Routes(r *httpx.Router) {
	r.Workspace("GET /clusters/{cluster}/access", httpx.Admin, "", func(_ http.ResponseWriter, r *http.Request) (any, error) {
		c, err := s.Clusters.FromRequest(r)
		if err != nil {
			return nil, err
		}
		return s.List(r.Context(), c)
	})
	r.Workspace("POST /clusters/{cluster}/access/users", httpx.Admin, "database_user.create", func(w http.ResponseWriter, r *http.Request) (any, error) {
		if err := mayGrant(r); err != nil {
			return nil, err
		}
		var in struct {
			Name  string
			Roles []string
		}
		if err := httpx.Decode(w, r, &in); err != nil {
			return nil, err
		}
		name, err := checkIdent(in.Name, "user")
		if err != nil {
			return nil, err
		}
		c, err := s.Clusters.FromRequest(r)
		if err != nil {
			return nil, err
		}
		httpx.Target(r, fmt.Sprintf("%s: %s (%s)", c.Cluster.Name, name, strings.Join(in.Roles, ", ")))
		password, err := s.CreateUser(r.Context(), c, name, in.Roles)
		return map[string]string{"password": password}, err
	})
	r.Workspace("PUT /clusters/{cluster}/access/users/{name}", httpx.Admin, "database_user.roles", func(w http.ResponseWriter, r *http.Request) (any, error) {
		if err := mayGrant(r); err != nil {
			return nil, err
		}
		var in struct{ Roles []string }
		if err := httpx.Decode(w, r, &in); err != nil {
			return nil, err
		}
		c, err := s.Clusters.FromRequest(r)
		if err != nil {
			return nil, err
		}
		httpx.Target(r, fmt.Sprintf("%s: %s (%s)", c.Cluster.Name, r.PathValue("name"), strings.Join(in.Roles, ", ")))
		return nil, s.SetRoles(r.Context(), c, r.PathValue("name"), in.Roles)
	})
	r.Workspace("POST /clusters/{cluster}/access/users/{name}/password", httpx.Admin, "database_user.password", func(_ http.ResponseWriter, r *http.Request) (any, error) {
		if err := mayGrant(r); err != nil {
			return nil, err
		}
		c, err := s.Clusters.FromRequest(r)
		if err != nil {
			return nil, err
		}
		if _, err := s.editable(r.Context(), c, r.PathValue("name")); err != nil {
			return nil, err
		}
		httpx.Target(r, c.Cluster.Name+": "+r.PathValue("name"))
		password, clause := identified()
		return map[string]string{"password": password}, exec(r.Context(), c, `alter user `+clusters.Ident(r.PathValue("name"))+c.OnCluster()+clause)
	})
	r.Workspace("DELETE /clusters/{cluster}/access/users/{name}", httpx.Admin, "database_user.drop", func(_ http.ResponseWriter, r *http.Request) (any, error) {
		c, err := s.Clusters.FromRequest(r)
		if err != nil {
			return nil, err
		}
		if _, err := s.editable(r.Context(), c, r.PathValue("name")); err != nil {
			return nil, err
		}
		httpx.Target(r, c.Cluster.Name+": "+r.PathValue("name"))
		return nil, exec(r.Context(), c, `drop user `+clusters.Ident(r.PathValue("name"))+c.OnCluster())
	})
	r.Workspace("POST /clusters/{cluster}/access/roles", httpx.Admin, "database_role.create", func(w http.ResponseWriter, r *http.Request) (any, error) {
		if err := mayGrant(r); err != nil {
			return nil, err
		}
		var in struct {
			Name, Preset string
			Databases    []string
		}
		if err := httpx.Decode(w, r, &in); err != nil {
			return nil, err
		}
		name, err := checkIdent(in.Name, "role")
		if err != nil {
			return nil, err
		}
		c, err := s.Clusters.FromRequest(r)
		if err != nil {
			return nil, err
		}
		httpx.Target(r, fmt.Sprintf("%s: %s (%s on %s)", c.Cluster.Name, name, in.Preset, strings.Join(in.Databases, ", ")))
		return nil, s.CreateRole(r.Context(), c, name, in.Preset, in.Databases)
	})
}

// mayGrant refuses API tokens without SQL. A database login they create would let
// them query ClickHouse directly.
func mayGrant(r *http.Request) error {
	if !httpx.Caller(r.Context()).AllowSQL {
		return httpx.Errorf(http.StatusForbidden, "This API token may not run SQL, so it cannot give out database access either.")
	}
	return nil
}

// Tools registers the module's MCP tools.
func (s *Service) Tools(t *mcpx.Registry) {
	mcpx.Add(t, mcpx.Tool{Name: "list_database_users", Role: httpx.Admin,
		Description: "List the users and roles defined inside a ClickHouse cluster, with their grants and role membership."},
		func(ctx context.Context, p httpx.Principal, in struct {
			ClusterID string `json:"cluster_id"`
		}) (*Access, error) {
			c, err := s.Clusters.Conn(ctx, p.WorkspaceID, in.ClusterID)
			if err != nil {
				return nil, err
			}
			return s.List(ctx, c)
		})
}
