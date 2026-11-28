import type { CartLine, Customer, Product, TrackedOrder } from "../types";

export async function fetchProducts(params: Record<string, string>): Promise<Product[]> {
  const qs = new URLSearchParams(Object.entries(params).filter(([, v]) => v));
  const res = await fetch(`/api/products?${qs}`);
  if (!res.ok) throw new Error("Could not load frames");
  return res.json();
}

export async function placeOrder(c: Customer, lines: CartLine[]): Promise<{ id: number; total: number }> {
  const res = await fetch("/api/orders", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ ...c, items: lines.map((l) => ({ productId: l.product.id, qty: l.qty })) }),
  });
  const data = await res.json();
  if (!res.ok) throw new Error(data.error ?? "Order failed");
  return data;
}

export async function trackOrder(id: string, phone: string): Promise<TrackedOrder> {
  const qs = new URLSearchParams({ id, phone });
  const res = await fetch(`/api/track?${qs}`);
  const data = await res.json();
  if (!res.ok) throw new Error(data.error ?? "Could not check your order");
  return data;
}
