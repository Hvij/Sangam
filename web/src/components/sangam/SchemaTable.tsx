import type { KafkaInferredField } from '@/api/client';
import { Pill } from './Pill';

function nullabilityLabel(
  name: string,
  orderBy: string,
  eventTimeColumn: string,
): { text: string; key: boolean } {
  if (name === eventTimeColumn) return { text: 'NOT NULL · event time', key: true };
  const orderByCols = orderBy.split(',').map((s) => s.trim().replace(/`/g, ''));
  if (orderByCols.includes(name)) return { text: 'NOT NULL · sort key', key: true };
  return { text: 'Nullable', key: false };
}

interface SchemaTableProps {
  schema: KafkaInferredField[];
  orderBy: string;
  eventTimeColumn: string;
  onSchemaChange?: (schema: KafkaInferredField[]) => void;
  editable?: boolean;
  className?: string;
}

export function SchemaTable({
  schema,
  orderBy,
  eventTimeColumn,
  onSchemaChange,
  editable = !!onSchemaChange,
  className = '',
}: SchemaTableProps) {
  return (
    <table className={`sg-table ${className}`.trim()} style={{ fontSize: 13 }}>
      <thead>
        <tr>
          <th>Column</th>
          <th>Type</th>
          <th>Nullability</th>
        </tr>
      </thead>
      <tbody>
        {schema.map((field, index) => {
          const isEventTime = field.name === eventTimeColumn;
          const nb = nullabilityLabel(field.name, orderBy, eventTimeColumn);
          return (
            <tr key={field.name}>
              <td>
                <code>{field.name}</code>
              </td>
              <td>
                {editable && onSchemaChange ? (
                  <>
                    <input
                      className="sg-input"
                      value={field.type}
                      onChange={(e) => {
                        const next = schema.slice();
                        next[index] = { ...field, type: e.target.value };
                        onSchemaChange(next);
                      }}
                      style={{ width: 200 }}
                    />
                    {isEventTime && !/^(Nullable\()?Date/i.test(field.type) && (
                      <span style={{ fontSize: 11, color: 'var(--text-muted)', marginLeft: 6 }}>
                        → DateTime64(3)
                      </span>
                    )}
                  </>
                ) : (
                  field.type
                )}
              </td>
              <td>
                <Pill kind={nb.key ? 'info' : 'neutral'} label={nb.text} />
              </td>
            </tr>
          );
        })}
      </tbody>
    </table>
  );
}
