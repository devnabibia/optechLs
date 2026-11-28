import type { Product } from "../types";
import { kes } from "../format";
import Glasses from "./Glasses";

export default function ProductCard({ p, onAdd, index }: { p: Product; onAdd: (p: Product) => void; index: number }) {
  return (
    <article className="card" style={{ animationDelay: `${index * 70}ms` }}>
      <div className="art">
        {p.image
          ? <img src={p.image} alt={p.name} loading="lazy" />
          : <Glasses shape={p.shape} color={p.color} />}
      </div>
      <div className="meta">
        <span className="badge">{p.shape}</span>
        {p.stock > 0 && p.stock <= 5 && <span className="badge hot">Only {p.stock} left</span>}
      </div>
      <h3>{p.name}</h3>
      <p className="muted">{p.brand} · {p.color}</p>
      <p className="desc">{p.description}</p>
      <div className="row">
        <span className="price">{kes(p.price)}</span>
        <button className="btn" disabled={p.stock === 0} onClick={() => onAdd(p)}>
          {p.stock === 0 ? "Sold out" : "Add to cart"}
        </button>
      </div>
    </article>
  );
}
