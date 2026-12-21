import { useState } from 'react';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Button } from '@/components/ui/button';
import { formatDateTimeID } from '@/lib/format';
import { useT } from '@/lib/i18n';
import { useAuditLogs } from '@/features/finance/hooks/use-finance';

export function AuditLogsPage() {
  const { tr } = useT();
  const [action, setAction] = useState('');
  const [entityType, setEntityType] = useState('');
  const [page, setPage] = useState(1);

  const { data, isLoading } = useAuditLogs({
    action: action || undefined,
    entity_type: entityType || undefined,
    page,
    per_page: 20,
  });

  const items = data?.items || [];
  const meta = data?.meta;

  return (
    <div className="space-y-6">
      <div>
        <h1 className="text-2xl font-bold tracking-tight">{tr('Audit Log Aktivitas', 'Activity Audit Logs')}</h1>
        <p className="text-sm text-muted-foreground">
          {tr('Catatan aktivitas penting sistem (append-only) untuk transparansi dan keamanan bisnis.', 'Append-only log of critical business actions for transparency and security.')}
        </p>
      </div>

      <Card>
        <CardHeader className="pb-3">
          <div className="flex flex-wrap items-center justify-between gap-3">
            <div>
              <CardTitle className="text-base">{tr('Riwayat Audit', 'Audit History')}</CardTitle>
              <CardDescription>{tr('Filter berdasarkan jenis entitas atau aksi.', 'Filter by entity type or action.')}</CardDescription>
            </div>
            <div className="flex flex-wrap gap-2">
              <select
                value={entityType}
                onChange={(e) => {
                  setEntityType(e.target.value);
                  setPage(1);
                }}
                className="h-9 rounded-md border bg-background px-3 text-sm"
              >
                <option value="">{tr('Semua Entitas', 'All Entities')}</option>
                <option value="SALE">SALE</option>
                <option value="INCOME">INCOME</option>
                <option value="EXPENSE">EXPENSE</option>
                <option value="PRODUCT">PRODUCT</option>
                <option value="INVENTORY">INVENTORY</option>
                <option value="BUSINESS">BUSINESS</option>
              </select>
              <select
                value={action}
                onChange={(e) => {
                  setAction(e.target.value);
                  setPage(1);
                }}
                className="h-9 rounded-md border bg-background px-3 text-sm"
              >
                <option value="">{tr('Semua Aksi', 'All Actions')}</option>
                <option value="SALE_VOID">SALE_VOID</option>
                <option value="INCOME_CREATE">INCOME_CREATE</option>
                <option value="INCOME_UPDATE">INCOME_UPDATE</option>
                <option value="INCOME_VOID">INCOME_VOID</option>
                <option value="EXPENSE_CREATE">EXPENSE_CREATE</option>
                <option value="EXPENSE_UPDATE">EXPENSE_UPDATE</option>
                <option value="EXPENSE_VOID">EXPENSE_VOID</option>
                <option value="STOCK_IN">STOCK_IN</option>
                <option value="STOCK_OUT">STOCK_OUT</option>
                <option value="STOCK_ADJUST">STOCK_ADJUST</option>
              </select>
            </div>
          </div>
        </CardHeader>
        <CardContent>
          {isLoading ? (
            <div className="py-10 text-center text-sm text-muted-foreground">Memuat audit log...</div>
          ) : items.length === 0 ? (
            <div className="py-10 text-center text-sm text-muted-foreground">Belum ada catatan audit log.</div>
          ) : (
            <div className="overflow-x-auto">
              <table className="w-full text-sm">
                <thead>
                  <tr className="border-b text-left text-muted-foreground">
                    <th className="py-2 pr-3">{tr('Waktu', 'Time')}</th>
                    <th className="py-2 pr-3">{tr('User', 'User')}</th>
                    <th className="py-2 pr-3">{tr('Aksi', 'Action')}</th>
                    <th className="py-2 pr-3">Entitas</th>
                    <th className="py-2 pr-3">Detail Perubahan</th>
                  </tr>
                </thead>
                <tbody>
                  {items.map((log) => (
                    <tr key={log.id} className="border-b last:border-0 align-top">
                      <td className="py-2.5 pr-3 whitespace-nowrap text-xs">{formatDateTimeID(log.created_at)}</td>
                      <td className="py-2.5 pr-3 font-medium">{log.user_name}</td>
                      <td className="py-2.5 pr-3">
                        <span className="inline-flex rounded bg-muted px-2 py-0.5 font-mono text-xs">{log.action}</span>
                      </td>
                      <td className="py-2.5 pr-3 text-xs">
                        <div>{log.entity_type}</div>
                        {log.entity_id && <div className="text-muted-foreground font-mono">{log.entity_id.slice(0, 8)}...</div>}
                      </td>
                      <td className="py-2.5 pr-3 text-xs font-mono max-w-md break-all">
                        {log.new_value ? JSON.stringify(log.new_value) : '-'}
                      </td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          )}

          {meta && meta.total_pages > 1 && (
            <div className="mt-4 flex items-center justify-between text-sm text-muted-foreground">
              <span>
                Halaman {meta.page} dari {meta.total_pages} (Total {meta.total})
              </span>
              <div className="flex gap-2">
                <Button variant="outline" size="sm" disabled={page <= 1} onClick={() => setPage((p) => p - 1)}>
                  Sebelumnya
                </Button>
                <Button
                  variant="outline"
                  size="sm"
                  disabled={page >= meta.total_pages}
                  onClick={() => setPage((p) => p + 1)}
                >
                  Berikutnya
                </Button>
              </div>
            </div>
          )}
        </CardContent>
      </Card>
    </div>
  );
}
