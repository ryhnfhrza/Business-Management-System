import { useState } from 'react';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { getApiErrorMessage } from '@/lib/api-client';
import { useCreateSupplier } from '../hooks/use-suppliers';

interface QuickCreateSupplierModalProps {
  open: boolean;
  onClose: () => void;
  onCreated: (supplierId: string) => void;
}

export function QuickCreateSupplierModal({ open, onClose, onCreated }: QuickCreateSupplierModalProps) {
  const createMut = useCreateSupplier();
  const [name, setName] = useState('');
  const [contactName, setContactName] = useState('');
  const [phone, setPhone] = useState('');
  const [address, setAddress] = useState('');

  if (!open) return null;

  const handleSave = async () => {
    if (name.trim().length < 2) return;
    const created = await createMut.mutateAsync({
      name: name.trim(),
      contact_person: contactName.trim() || undefined,
      phone: phone.trim() || undefined,
      address: address.trim() || undefined,
    });
    onCreated(created.id);
    setName('');
    setContactName('');
    setPhone('');
    setAddress('');
    onClose();
  };

  return (
    <div className="fixed inset-0 z-50 flex items-center justify-center bg-black/60 p-4" role="dialog" aria-modal="true">
      <Card className="w-full max-w-md">
        <CardHeader>
          <CardTitle>Tambah Pemasok / Supplier Baru</CardTitle>
          <CardDescription>Pemasok baru akan langsung terpilih setelah disimpan.</CardDescription>
        </CardHeader>
        <CardContent className="space-y-3">
          {createMut.isError && (
            <p className="text-xs text-destructive">{getApiErrorMessage(createMut.error)}</p>
          )}
          <div className="space-y-1">
            <Label>Nama Pemasok *</Label>
            <Input value={name} onChange={(e) => setName(e.target.value)} placeholder="CV Sumber Jaya" />
          </div>
          <div className="grid grid-cols-2 gap-3">
            <div className="space-y-1">
              <Label>PIC / Kontak</Label>
              <Input value={contactName} onChange={(e) => setContactName(e.target.value)} placeholder="Pak Hendra" />
            </div>
            <div className="space-y-1">
              <Label>No. Telepon</Label>
              <Input value={phone} onChange={(e) => setPhone(e.target.value)} placeholder="08123456789" />
            </div>
          </div>
          <div className="space-y-1">
            <Label>Alamat (Opsional)</Label>
            <Input value={address} onChange={(e) => setAddress(e.target.value)} placeholder="Jl. Industri No. 12" />
          </div>
          <div className="flex justify-end gap-2 pt-2">
            <Button type="button" variant="outline" size="sm" onClick={onClose}>
              Batal
            </Button>
            <Button
              type="button"
              size="sm"
              disabled={name.trim().length < 2 || createMut.isPending}
              onClick={() => void handleSave()}
            >
              {createMut.isPending ? 'Menyimpan...' : 'Simpan Pemasok'}
            </Button>
          </div>
        </CardContent>
      </Card>
    </div>
  );
}
