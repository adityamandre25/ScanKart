import { FormEvent, useEffect, useRef, useState } from 'react';
import { Html5Qrcode } from 'html5-qrcode';

interface QRScannerProps {
  onScan: (sku: string) => void;
  loading?: boolean;
}

const SCAN_COOLDOWN_MS = 2500;
const READER_ELEMENT_ID = 'scankart-qr-reader';

export function QRScanner({ onScan, loading }: QRScannerProps) {
  const [scanning, setScanning] = useState(false);
  const [cameraError, setCameraError] = useState('');
  const [manualSKU, setManualSKU] = useState('');

  const scannerRef = useRef<Html5Qrcode | null>(null);
  const lastScanRef = useRef<{ sku: string; time: number }>({ sku: '', time: 0 });

  const stopScanner = async () => {
    if (scannerRef.current) {
      try {
        if (scannerRef.current.isScanning) {
          await scannerRef.current.stop();
        }
        scannerRef.current.clear();
      } catch {
      }
      scannerRef.current = null;
    }
    setScanning(false);
  };

  useEffect(() => {
    return () => {
      void stopScanner();
    };
  }, []);

  const startScanner = async () => {
    setCameraError('');
    try {
      const scanner = new Html5Qrcode(READER_ELEMENT_ID);
      scannerRef.current = scanner;
      setScanning(true);

      await scanner.start(
        { facingMode: 'environment' },
        { fps: 10, qrbox: { width: 220, height: 220 } },
        (decodedText) => {
          const sku = decodedText.trim();
          const now = Date.now();
          if (
            !sku ||
            (lastScanRef.current.sku === sku && now - lastScanRef.current.time < SCAN_COOLDOWN_MS)
          ) {
            return;
          }
          lastScanRef.current = { sku, time: now };
          void stopScanner();
          onScan(sku);
        },
        () => {
        }
      );
    } catch (err) {
      setScanning(false);
      setCameraError(
        err instanceof Error ? err.message : 'Unable to access camera. You can enter a SKU manually below.'
      );
    }
  };

  const handleManualSubmit = (e: FormEvent) => {
    e.preventDefault();
    const sku = manualSKU.trim();
    if (!sku) return;
    onScan(sku);
  };

  return (
    <div className="bg-white rounded-xl border border-slate-200 p-4 sm:p-5 space-y-4">
      <div className="flex items-center justify-between gap-3">
        <div>
          <h2 className="text-base font-semibold text-slate-900">Scan Product QR</h2>
          <p className="text-xs text-slate-500">Point your camera at a product QR code</p>
        </div>

        {!scanning ? (
          <button
            type="button"
            onClick={startScanner}
            disabled={loading}
            className="rounded-lg bg-slate-900 text-white px-4 py-2 text-sm font-medium hover:bg-slate-800 disabled:opacity-50 cursor-pointer"
          >
            Scan Product QR
          </button>
        ) : (
          <button
            type="button"
            onClick={() => void stopScanner()}
            className="rounded-lg bg-red-600 text-white px-4 py-2 text-sm font-medium hover:bg-red-700 cursor-pointer"
          >
            Stop Camera
          </button>
        )}
      </div>

      <div
        id={READER_ELEMENT_ID}
        className={scanning ? 'w-full max-w-xs mx-auto overflow-hidden rounded-lg border border-slate-200' : 'hidden'}
      />

      {cameraError && (
        <p className="text-sm text-amber-700 bg-amber-50 border border-amber-200 rounded-lg px-3 py-2">
          {cameraError}
        </p>
      )}

      <form onSubmit={handleManualSubmit} className="flex gap-2 pt-1">
        <input
          type="text"
          value={manualSKU}
          onChange={(e) => setManualSKU(e.target.value)}
          placeholder="Or enter SKU manually (e.g. SKU-1001)"
          className="flex-1 rounded-lg border border-slate-300 px-3 py-2 text-sm focus:outline-none focus:ring-2 focus:ring-slate-900"
        />
        <button
          type="submit"
          disabled={loading || !manualSKU.trim()}
          className="rounded-lg border border-slate-300 bg-slate-100 px-4 py-2 text-sm font-medium text-slate-800 hover:bg-slate-200 disabled:opacity-50 cursor-pointer"
        >
          Lookup
        </button>
      </form>
    </div>
  );
}
