import { useEffect, useState } from "react";
import { fetchProducts, placeOrder } from "./api/client";
import About from "./components/About";
import Cart from "./components/Cart";
import Contact from "./components/Contact";
import Track from "./components/Track";
import Filters from "./components/Filters";
import Glasses from "./components/Glasses";
import ProductCard from "./components/ProductCard";
import { SHOP } from "./config";
import { kes } from "./format";
import type { CartLine, Customer, Filters as F, Product } from "./types";

const go = (id: string) => document.getElementById(id)?.scrollIntoView({ behavior: "smooth" });

export default function App() {
  const [products, setProducts] = useState<Product[]>([]);
  const [filters, setFilters] = useState<F>({ q: "", shape: "", maxPrice: "" });
  const [cart, setCart] = useState<CartLine[]>([]);
  const [error, setError] = useState("");
  const [confirmation, setConfirmation] = useState("");
  const [toast, setToast] = useState("");

  const load = () => fetchProducts({ ...filters }).then(setProducts).catch((e: Error) => setError(e.message));
  useEffect(() => { load(); }, [filters]);
  useEffect(() => {
    if (!toast) return;
    const t = setTimeout(() => setToast(""), 1800);
    return () => clearTimeout(t);
  }, [toast]);

  const add = (p: Product) => {
    setCart((c) => {
      if (!c.some((l) => l.product.id === p.id)) return [...c, { product: p, qty: 1 }];
      return c.map((l) => (l.product.id === p.id ? { ...l, qty: Math.min(l.qty + 1, p.stock) } : l));
    });
    setToast(`${p.name} added to cart`);
  };
  const count = cart.reduce((s, l) => s + l.qty, 0);

  async function checkout(customer: Customer) {
    setError("");
    try {
      const order = await placeOrder(customer, cart);
      setConfirmation(`Thank you. Order #${order.id} placed! Total ${kes(order.total)}. Save your order number: you can track it below with your phone number.`);
      setCart([]);
      load();
    } catch (err) {
      setError((err as Error).message);
    }
  }

  return (
    <>
      <nav className="nav">
        <a className="logo" href="#top" onClick={() => go("top")}>
          <span className="logo-mark"><Glasses shape="round" color="gold" /></span>{SHOP.name}
        </a>
        <div className="nav-links">
          <button className="navbtn" onClick={() => go("shop")}>Shop</button>
          <button className="navbtn" onClick={() => go("track")}>Track order</button>
          <button className="navbtn" onClick={() => go("about")}>About</button>
          <button className="navbtn" onClick={() => go("contact")}>Contact</button>
          <button className="navbtn cartbtn" onClick={() => go("cart")} aria-label={`Cart, ${count} items`}>
            Bag <span className={`count ${count ? "on" : ""}`}>{count}</span>
          </button>
        </div>
      </nav>

      <header id="top" className="hero">
        <div className="hero-text">
          <p className="eyebrow">The new collection</p>
          <h1>See clearly.<br /><span>Look timeless.</span></h1>
          <p className="lead">Considered eyewear, thoughtfully priced. Frames made to be worn every day.</p>
          <div className="cta">
            <button className="btn big" onClick={() => go("shop")}>Explore the collection</button>
            <button className="btn ghost big" onClick={() => go("contact")}>Contact us</button>
          </div>
        </div>
        <div className="hero-art"><img src="/products/rect-brown.jpg" alt="Brown rectangle sunglasses with gold accents" /></div>
      </header>

      <main className="page" id="shop">
        <div className="shop-head">
          <h2>The Collection</h2>
          <Filters value={filters} onChange={setFilters} />
        </div>
        {error && <p role="alert" className="note err">{error}</p>}
        {confirmation && <p role="status" className="note ok">{confirmation}</p>}
        <div className="layout">
          <section className="grid" aria-label="Frames">
            {products.length === 0 && <p className="muted">No frames match. Clear a filter to see more.</p>}
            {products.map((p, i) => <ProductCard key={p.id} p={p} index={i} onAdd={add} />)}
          </section>
          <Cart lines={cart} onRemove={(id) => setCart((c) => c.filter((l) => l.product.id !== id))} onCheckout={checkout} />
        </div>
        <Track />
        <About />
        <Contact />
      </main>

      <footer className="footer">
        <p>© 2026 {SHOP.name} · <a href={`tel:${SHOP.phone}`}>{SHOP.phone}</a> · <a href={`mailto:${SHOP.email}`}>{SHOP.email}</a> · <a href={`https://x.com/${SHOP.twitterHandle}`} target="_blank" rel="noopener noreferrer">X</a> · <a href="/admin">Owner login</a></p>
      </footer>

      <div className={`toast ${toast ? "show" : ""}`} role="status">{toast}</div>
    </>
  );
}
