export interface Product {
  id: number; name: string; brand: string; shape: string;
  color: string; price: number; stock: number; description: string; image: string;
}
export interface CartLine { product: Product; qty: number }
export interface Customer { name: string; phone: string; address: string }
export interface Filters { q: string; shape: string; maxPrice: string }
export interface TrackedOrder {
  id: number; status: string; total: number; createdAt: string;
  items: { productId: number; qty: number; name?: string }[];
}
