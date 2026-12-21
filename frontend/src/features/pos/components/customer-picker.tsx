import { useState } from 'react';
import { UserCheck, UserPlus, X } from 'lucide-react';
import { Button } from '@/components/ui/button';
import { useCreateCustomer, usePOSCustomers } from '@/features/customers/hooks/use-customers';
import type { POSCustomerDTO } from '@/features/customers/api/customer-api';

interface CustomerPickerProps {
  selectedCustomer: POSCustomerDTO | null;
  onSelect: (c: POSCustomerDTO | null) => void;
}

export function CustomerPicker({ selectedCustomer, onSelect }: CustomerPickerProps) {
  const [customerSearch, setCustomerSearch] = useState('');
  const [quickCustOpen, setQuickCustOpen] = useState(false);
  const [quickCustName, setQuickCustName] = useState('');
  const [quickCustPhone, setQuickCustPhone] = useState('');

  const posCustomersQuery = usePOSCustomers(customerSearch);
  const createCustomerMutation = useCreateCustomer();

  const handleQuickCreateCustomer = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!quickCustName.trim()) return;
    const created = await createCustomerMutation.mutateAsync({
      name: quickCustName.trim(),
      phone: quickCustPhone.trim() || undefined,
    });
    onSelect({
      id: created.id,
      customer_code: created.customer_code,
      name: created.name,
      phone: created.phone,
      email: created.email,
    });
    setQuickCustName('');
    setQuickCustPhone('');
    setQuickCustOpen(false);
    setCustomerSearch('');
  };

  return (
    <div className="space-y-1.5 border-b pb-2.5">
      <div className="flex items-center justify-between">
        <span className="text-xs font-medium text-muted-foreground">Pelanggan (Opsional)</span>
        {!selectedCustomer && (
          <button
            type="button"
            onClick={() => setQuickCustOpen((v) => !v)}
            className="inline-flex items-center gap-1 text-xs font-medium text-primary hover:underline"
          >
            <UserPlus className="h-3 w-3" />
            {quickCustOpen ? 'Batal' : '+ Pelanggan Baru'}
          </button>
        )}
      </div>

      {quickCustOpen && !selectedCustomer && (
        <form onSubmit={handleQuickCreateCustomer} className="rounded-md border bg-muted/30 p-2 space-y-2">
          <input
            required
            maxLength={150}
            value={quickCustName}
            onChange={(e) => setQuickCustName(e.target.value)}
            placeholder="Nama pelanggan *"
            className="w-full rounded border border-input bg-background px-2 py-1 text-xs"
          />
          <div className="flex gap-1.5">
            <input
              maxLength={30}
              value={quickCustPhone}
              onChange={(e) => setQuickCustPhone(e.target.value)}
              placeholder="No. HP (opsional)"
              className="flex-1 rounded border border-input bg-background px-2 py-1 text-xs"
            />
            <Button type="submit" size="sm" className="h-7 px-2.5 text-xs" disabled={createCustomerMutation.isPending}>
              Simpan
            </Button>
          </div>
        </form>
      )}

      {selectedCustomer ? (
        <div className="flex items-center justify-between rounded-md border bg-muted/40 px-2.5 py-1.5 text-xs">
          <div className="flex items-center gap-2 min-w-0">
            <UserCheck className="h-3.5 w-3.5 text-emerald-600 shrink-0" />
            <div className="truncate">
              <span className="font-medium">{selectedCustomer.name}</span>
              {selectedCustomer.phone && (
                <span className="ml-1.5 text-muted-foreground">({selectedCustomer.phone})</span>
              )}
            </div>
          </div>
          <Button
            type="button"
            size="icon"
            variant="ghost"
            className="h-6 w-6 shrink-0"
            onClick={() => onSelect(null)}
            title="Hapus pilihan pelanggan"
          >
            <X className="h-3.5 w-3.5" />
          </Button>
        </div>
      ) : (
        <div className="relative">
          <input
            value={customerSearch}
            onChange={(e) => setCustomerSearch(e.target.value)}
            placeholder="Cari nama / HP pelanggan..."
            className="w-full rounded border border-input bg-background px-2.5 py-1.5 text-xs"
          />
          {customerSearch.trim().length > 0 && (
            <div className="absolute z-20 mt-1 max-h-40 w-full overflow-y-auto rounded-md border bg-popover shadow-md">
              {(posCustomersQuery.data || []).length === 0 ? (
                <div className="px-2.5 py-2 text-xs text-muted-foreground">Pelanggan tidak ditemukan</div>
              ) : (
                (posCustomersQuery.data || []).map((c) => (
                  <button
                    key={c.id}
                    type="button"
                    onClick={() => {
                      onSelect(c);
                      setCustomerSearch('');
                    }}
                    className="w-full text-left px-2.5 py-1.5 text-xs hover:bg-accent flex justify-between"
                  >
                    <span className="font-medium">{c.name}</span>
                    <span className="text-muted-foreground">{c.phone || c.customer_code}</span>
                  </button>
                ))
              )}
            </div>
          )}
        </div>
      )}
    </div>
  );
}
