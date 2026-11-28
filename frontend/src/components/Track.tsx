import { FormEvent, useState } from "react";
import { trackOrder } from "../api/client";
import { kes } from "../format";
import type { TrackedOrder } from "../types";

const STEPS: [string, string][] = [["new", "Received"], ["confirmed", "Confirmed"], ["delivered", "Delivered"]];

export default function Track() {
  const [id, setId] = useState("");
  const [phone, setPhone] = useState("");
  const [order, setOrder] = useState<TrackedOrder | null>(null);
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);

  async function submit(e: FormEvent) {
    e.preventDefault();
    setError(""); setOrder(null); setBusy(true);
    try {
      setOrder(await trackOrder(id.replace("#", "").trim(), phone));
    } catch (err) {
      setError((err as Error).message);
    } finally {
      setBusy(false);
    }
  }

  const idx = order ? STEPS.findIndex(([k]) => k === order.status) : -1;

  return (
    <section id="track" className="track">
      <h2>Track your order</h2>
      <p className="muted">Enter your order number and the phone number you ordered with.</p>
      <form className="track-form" onSubmit={submit}>
        <input required inputMode="numeric" placeholder="Order number (e.g. 12)" value={id} onChange={(e) => setId(e.target.value)} />
        <input required inputMode="tel" placeholder="Phone number" value={phone} onChange={(e) => setPhone(e.target.value)} />
        <button className="btn" disabled={busy}>{busy ? "Checking…" : "Track"}</button>
      </form>
      {error && <p role="alert" className="note err">{error}</p>}
      {order && (
        <div className="track-card" role="status">
          <b>Order #{order.id}</b> · {kes(order.total)}
          {order.status === "cancelled" ? (
            <p className="note err">This order was cancelled. Contact us if you have questions.</p>
          ) : (
            <div className="steps">
              {STEPS.map(([k, label], i) => (
                <div key={k} className={`step ${i <= idx ? "done" : ""}`}><i>{i <= idx ? "✓" : i + 1}</i>{label}</div>
              ))}
            </div>
          )}
          <ul>{order.items.map((i, n) => <li key={n}>{i.name ?? `Item ${i.productId}`} × {i.qty}</li>)}</ul>
        </div>
      )}
    </section>
  );
}
