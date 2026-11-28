import type { Filters as F } from "../types";

const SHAPES = ["oval", "round", "rectangle"];

export default function Filters({ value, onChange }: { value: F; onChange: (f: F) => void }) {
  return (
    <div className="filters">
      <input placeholder="Search frames" value={value.q} onChange={(e) => onChange({ ...value, q: e.target.value })} />
      <select value={value.shape} onChange={(e) => onChange({ ...value, shape: e.target.value })}>
        <option value="">All shapes</option>
        {SHAPES.map((s) => <option key={s}>{s}</option>)}
      </select>
      <input type="number" min="0" placeholder="Max price" value={value.maxPrice} onChange={(e) => onChange({ ...value, maxPrice: e.target.value })} />
    </div>
  );
}
