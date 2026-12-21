import { useEffect, useRef, useState } from 'react';
import { Camera, X } from 'lucide-react';
import { Button } from './button';

interface BarcodeScannerModalProps {
  open: boolean;
  onClose: () => void;
  onDetected: (code: string) => void;
}

interface BarcodeDetectorLike {
  detect: (source: HTMLVideoElement) => Promise<Array<{ rawValue: string }>>;
}

export function BarcodeScannerModal({ open, onClose, onDetected }: BarcodeScannerModalProps) {
  const videoRef = useRef<HTMLVideoElement | null>(null);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    if (!open) return;

    let cancelled = false;
    let stream: MediaStream | null = null;
    let timer: number | null = null;

    const startCamera = async () => {
      setError(null);
      if (!navigator.mediaDevices?.getUserMedia) {
        setError('Browser ini tidak mendukung akses kamera. Gunakan scanner USB/Bluetooth atau ketik manual.');
        return;
      }

      try {
        stream = await navigator.mediaDevices.getUserMedia({
          video: { facingMode: 'environment' },
          audio: false,
        });
        if (cancelled) {
          stream.getTracks().forEach((t) => t.stop());
          return;
        }
        if (videoRef.current) {
          videoRef.current.srcObject = stream;
          await videoRef.current.play();
        }

        const DetectorCtor = (window as unknown as {
          BarcodeDetector?: new (opts: { formats: string[] }) => BarcodeDetectorLike;
        }).BarcodeDetector;

        if (!DetectorCtor) {
          setError(
            'Kamera aktif, namun browser belum mendukung deteksi barcode otomatis (BarcodeDetector). Gunakan Chrome/Edge terbaru atau scanner USB/Bluetooth.',
          );
          return;
        }

        const detector = new DetectorCtor({
          formats: ['ean_13', 'ean_8', 'code_128', 'code_39', 'upc_a', 'upc_e', 'qr_code'],
        });

        const scanFrame = async () => {
          if (cancelled || !videoRef.current) return;
          try {
            const results = await detector.detect(videoRef.current);
            if (results.length > 0 && results[0].rawValue) {
              onDetected(results[0].rawValue);
              onClose();
              return;
            }
          } catch {
            // Ignore transient frame read error
          }
          timer = window.setTimeout(scanFrame, 250);
        };

        timer = window.setTimeout(scanFrame, 300);
      } catch {
        setError('Gagal mengakses kamera. Pastikan izin kamera sudah diberikan.');
      }
    };

    void startCamera();

    return () => {
      cancelled = true;
      if (timer !== null) window.clearTimeout(timer);
      if (stream) {
        stream.getTracks().forEach((t) => t.stop());
      }
    };
  }, [open, onClose, onDetected]);

  if (!open) return null;

  return (
    <div className="fixed inset-0 z-50 flex items-center justify-center bg-black/60 p-4" role="dialog" aria-modal="true" aria-label="Scan Barcode Kamera">
      <div className="w-full max-w-md rounded-xl border bg-card text-card-foreground shadow-xl overflow-hidden">
        <div className="flex items-center justify-between border-b px-5 py-3.5">
          <div className="flex items-center gap-2 font-medium text-sm">
            <Camera className="h-4 w-4" />
            <span>Scan Barcode via Kamera</span>
          </div>
          <Button type="button" variant="ghost" size="icon" onClick={onClose} aria-label="Tutup scanner">
            <X className="h-4 w-4" />
          </Button>
        </div>

        <div className="p-5 space-y-3">
          <div className="relative aspect-video w-full overflow-hidden rounded-lg bg-black">
            <video ref={videoRef} className="h-full w-full object-cover" muted playsInline />
          </div>
          {error ? (
            <p className="text-xs text-destructive">{error}</p>
          ) : (
            <p className="text-xs text-muted-foreground">
              Arahkan barcode produk ke kamera. Scanner USB / Bluetooth juga dapat langsung digunakan pada kolom barcode.
            </p>
          )}
          <div className="flex justify-end">
            <Button type="button" variant="outline" size="sm" onClick={onClose}>
              Tutup
            </Button>
          </div>
        </div>
      </div>
    </div>
  );
}
