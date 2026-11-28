import { FormEvent, useState } from "react";
import type { CartLine, Customer } from "../types";
import { kes } from "../format";

interface Props {
  lines: CartLine[];
  onRemove: (id: number) => void;
  onCheckout: (c: Customer) => void;
}

export default function Cart({ lines, onRemove, onCheckout }: Props) {
  const [c, setC] = useState<Customer>({ name: "", phone: "", address: "" });
  const total = lines.reduce((s, l) => s + l.product.price * l.qty, 0);
  const submit = (e: FormEvent) => { e.preventDefault(); onCheckout(c); };

  return (
    <aside id="cart" className="cart" aria-label="Cart">
      <h2>Your bag</h2>
      {lines.length === 0 ? <p className="muted">Your bag is empty. Select a frame to begin.</p> : (
        <>
          <ul>
            {lines.map((l) => (
              <li key={l.product.id}>
                {l.product.name} × {l.qty} <b>{kes(l.product.price * l.qty)}</b>
                <button className="link" onClick={() => onRemove(l.product.id)}>Remove</button>
              </li>
            ))}
          </ul>
          <p className="price">Total {kes(total)}</p>
          <form onSubmit={submit}>
            <input required placeholder="Full name" value={c.name} onChange={(e) => setC({ ...c, name: e.target.value })} />
            <input required placeholder="Phone" value={c.phone} onChange={(e) => setC({ ...c, phone: e.target.value })} />
            <input required placeholder="Delivery address" value={c.address} onChange={(e) => setC({ ...c, address: e.target.value })} />
            <button className="btn">Place order</button>
          </form>
        </>
      )}
    </aside>
  );
}
