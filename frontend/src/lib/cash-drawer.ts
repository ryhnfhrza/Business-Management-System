// WebSerial ESC/POS Cash Drawer helper.
// Triggers the standard RJ11 cash drawer kick command (ESC p 0 25 250) on a connected serial thermal printer.

interface SerialPortLike {
  open: (options: { baudRate: number }) => Promise<void>;
  close: () => Promise<void>;
  writable?: WritableStream<Uint8Array>;
}

let activePort: SerialPortLike | null = null;

export function isWebSerialSupported(): boolean {
  return typeof navigator !== 'undefined' && 'serial' in navigator;
}

export function hasConnectedCashDrawer(): boolean {
  return activePort !== null;
}

export async function connectCashDrawerPrinter(): Promise<boolean> {
  if (!isWebSerialSupported()) return false;
  try {
    const serial = (navigator as unknown as {
      serial: { requestPort: () => Promise<SerialPortLike> };
    }).serial;
    const port = await serial.requestPort();
    await port.open({ baudRate: 9600 });
    activePort = port;
    return true;
  } catch {
    return false;
  }
}

export async function kickCashDrawer(): Promise<boolean> {
  if (!activePort || !activePort.writable) return false;
  try {
    const writer = activePort.writable.getWriter();
    // ESC p 0 25 250 — standard Epson/POS drawer kick pulse
    await writer.write(new Uint8Array([0x1b, 0x70, 0x00, 0x19, 0xfa]));
    writer.releaseLock();
    return true;
  } catch {
    return false;
  }
}
