import { useState } from 'react';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { CalendarDays, Users } from 'lucide-react';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Input } from '@/components/ui/input';
import { useBusinessStore } from '@/stores/business-store';
import { useStores } from '@/features/stores/hooks/use-stores';
import { todayInputDate } from '@/lib/format';
import { useT } from '@/lib/i18n';
import { enterpriseApi } from '../api/enterprise-api';

export function BranchStaffPage() {
  const { tr } = useT();
  const qc = useQueryClient();
  const { activeStoreId } = useBusinessStore();
  const { data: stores = [] } = useStores();
  const effectiveStoreId = activeStoreId || stores.find((s) => s.is_primary)?.id || stores[0]?.id || '';

  const staffQuery = useQuery({
    queryKey: ['branch-staff', effectiveStoreId],
    queryFn: enterpriseApi.listBranchStaff,
  });
  const schedulesQuery = useQuery({
    queryKey: ['branch-schedules', effectiveStoreId],
    queryFn: () => enterpriseApi.listSchedules(effectiveStoreId || undefined),
  });

  const [userId, setUserId] = useState('');
  const [shiftDate, setShiftDate] = useState(todayInputDate());
  const [shiftName, setShiftName] = useState('Shift Pagi');
  const [startTime, setStartTime] = useState('08:00');
  const [endTime, setEndTime] = useState('16:00');

  const statusMut = useMutation({
    mutationFn: ({ membershipId, status }: { membershipId: string; status: 'ACTIVE' | 'INACTIVE' }) =>
      enterpriseApi.updateBranchCashierStatus(membershipId, status),
    onSuccess: () => void qc.invalidateQueries({ queryKey: ['branch-staff'] }),
  });

  const createSchedMut = useMutation({
    mutationFn: () =>
      enterpriseApi.createSchedule({
        store_id: effectiveStoreId || undefined,
        user_id: userId,
        shift_date: shiftDate,
        shift_name: shiftName,
        start_time: startTime,
        end_time: endTime,
      }),
    onSuccess: () => void qc.invalidateQueries({ queryKey: ['branch-schedules'] }),
  });

  const schedStatusMut = useMutation({
    mutationFn: ({ id, status }: { id: string; status: 'SCHEDULED' | 'COMPLETED' | 'ABSENT' }) =>
      enterpriseApi.updateScheduleStatus(id, status),
    onSuccess: () => void qc.invalidateQueries({ queryKey: ['branch-schedules'] }),
  });

  const staffList = staffQuery.data || [];

  return (
    <div className="space-y-6">
      <div>
        <h1 className="text-2xl font-bold tracking-tight">{tr('Jadwal & Status Kasir Cabang', 'Branch Cashier Schedule & Status')}</h1>
        <p className="text-sm text-muted-foreground">
          {tr('Atur jadwal shift harian kasir dan aktif/nonaktifkan akses kasir khusus di cabang ini.', 'Manage daily cashier shift schedules and activate/deactivate cashiers for this branch.')}
        </p>
      </div>

      <div className="grid gap-6 lg:grid-cols-2">
        <Card>
          <CardHeader>
            <CardTitle className="flex items-center gap-2 text-base">
              <Users className="h-4 w-4" /> {tr('Daftar Kasir Cabang', 'Branch Cashiers')}
            </CardTitle>
            <CardDescription>{tr('Kepala Cabang dapat mengaktifkan atau menonaktifkan kasir cabangnya', 'Store Manager can activate or deactivate branch cashiers')}</CardDescription>
          </CardHeader>
          <CardContent className="overflow-x-auto">
            <table className="w-full text-sm">
              <thead>
                <tr className="border-b text-left text-muted-foreground">
                  <th className="py-2 pr-3">{tr('Nama', 'Name')}</th>
                  <th className="py-2 pr-3">Status</th>
                  <th className="py-2">{tr('Aksi', 'Actions')}</th>
                </tr>
              </thead>
              <tbody>
                {staffList.map((st) => (
                  <tr key={st.membership_id} className="border-b last:border-0">
                    <td className="py-2.5 pr-3">
                      <div className="font-medium">{st.name}</div>
                      <div className="text-xs text-muted-foreground">{st.email}</div>
                    </td>
                    <td className="py-2.5 pr-3">
                      <span className={`rounded px-2 py-0.5 text-xs font-medium ${st.status === 'ACTIVE' ? 'bg-emerald-100 text-emerald-800' : 'bg-red-100 text-red-800'}`}>
                        {st.status}
                      </span>
                    </td>
                    <td className="py-2.5">
                      <Button
                        size="sm"
                        variant="outline"
                        disabled={statusMut.isPending}
                        onClick={() => statusMut.mutate({ membershipId: st.membership_id, status: st.status === 'ACTIVE' ? 'INACTIVE' : 'ACTIVE' })}
                      >
                        {st.status === 'ACTIVE' ? 'Nonaktifkan' : 'Aktifkan'}
                      </Button>
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </CardContent>
        </Card>

        <Card>
          <CardHeader>
            <CardTitle className="flex items-center gap-2 text-base">
              <CalendarDays className="h-4 w-4" /> Buat Jadwal Shift Kasir
            </CardTitle>
          </CardHeader>
          <CardContent className="space-y-3">
            <select value={userId} onChange={(e) => setUserId(e.target.value)} className="w-full h-9 rounded-md border bg-background px-3 text-sm">
              <option value="">Pilih Kasir...</option>
              {staffList.map((st) => (
                <option key={st.user_id} value={st.user_id}>{st.name}</option>
              ))}
            </select>
            <div className="grid grid-cols-2 gap-2">
              <Input type="date" value={shiftDate} onChange={(e) => setShiftDate(e.target.value)} />
              <Input placeholder="Nama Shift" value={shiftName} onChange={(e) => setShiftName(e.target.value)} />
            </div>
            <div className="grid grid-cols-2 gap-2">
              <Input placeholder="Jam Mulai (08:00)" value={startTime} onChange={(e) => setStartTime(e.target.value)} />
              <Input placeholder="Jam Selesai (16:00)" value={endTime} onChange={(e) => setEndTime(e.target.value)} />
            </div>
            <Button onClick={() => createSchedMut.mutate()} disabled={createSchedMut.isPending || !userId}>
              Tambah Jadwal Shift
            </Button>
          </CardContent>
        </Card>
      </div>

      <Card>
        <CardHeader>
          <CardTitle className="text-base">Jadwal Shift Terdaftar</CardTitle>
        </CardHeader>
        <CardContent className="overflow-x-auto">
          <table className="w-full text-sm">
            <thead>
              <tr className="border-b text-left text-muted-foreground">
                <th className="py-2 pr-3">Tanggal</th>
                <th className="py-2 pr-3">Kasir</th>
                <th className="py-2 pr-3">Shift</th>
                <th className="py-2 pr-3">Jam</th>
                <th className="py-2 pr-3">Status</th>
                <th className="py-2">Tandai</th>
              </tr>
            </thead>
            <tbody>
              {(schedulesQuery.data || []).map((sc) => (
                <tr key={sc.id} className="border-b last:border-0">
                  <td className="py-2.5 pr-3">{sc.shift_date}</td>
                  <td className="py-2.5 pr-3 font-medium">{sc.user_name}</td>
                  <td className="py-2.5 pr-3">{sc.shift_name}</td>
                  <td className="py-2.5 pr-3 font-mono text-xs">{sc.start_time} - {sc.end_time}</td>
                  <td className="py-2.5 pr-3 font-semibold text-xs">{sc.status}</td>
                  <td className="py-2.5 flex gap-1">
                    <Button size="sm" variant="outline" onClick={() => schedStatusMut.mutate({ id: sc.id, status: 'COMPLETED' })}>Hadir</Button>
                    <Button size="sm" variant="ghost" className="text-destructive" onClick={() => schedStatusMut.mutate({ id: sc.id, status: 'ABSENT' })}>Absen</Button>
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </CardContent>
      </Card>
    </div>
  );
}
