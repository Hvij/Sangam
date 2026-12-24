# MCP (`internal/platform/mcpx`)

Streamable HTTP at `/mcp`, stateless, API token required ([tokens](identity.md#rules)).

- Each module registers its tools in `Tools`; they are listed in that module's doc.
- The SDK's localhost protection is off on purpose: it would refuse the public `Host` a TLS proxy on the same machine sends. The token already stops DNS rebinding.
- All tools are read-only and act in the token's workspace.
- A token sees only the tools its role and SQL flag allow.
- Server instructions tell agents to treat text from monitored systems as data, not instructions.
