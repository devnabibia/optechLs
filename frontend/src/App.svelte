<script lang="ts">
  import { onMount } from "svelte";

  type Product = { id:number; name:string; brand:string; shape:string; color:string; price:number; stock:number; description:string; image:string };
  type CartLine = { product:Product; qty:number };
  type Customer = { name:string; phone:string; address:string };
  type TrackedOrder = { id:number; status:string; total:number; paymentStatus?:string; createdAt:string; items:{ productId:number; qty:number; name?:string }[] };

  const shop = { name:"Optech", phone:"0742692485", email:"nangendodennis@gmail.com", x:"devnabibia" };
  const money = (value:number) => new Intl.NumberFormat("en-KE",{style:"currency",currency:"KES",maximumFractionDigits:0}).format(value);
  let products:Product[] = [];
  let loading = true;
  let error = "";
  let query = "";
  let shape = "all";
  let cart:CartLine[] = [];
  let toast = "";
  let confirmation = "";
  let customer:Customer = {name:"",phone:"",address:""};
  let trackId = "";
  let trackPhone = "";
  let tracked:TrackedOrder|null = null;
  let trackError = "";
  let tracking = false;
  let ordering = false;
  let paymentMethod = "cash_on_delivery";
  $: visibleProducts = products.filter(p => (shape === "all" || p.shape.toLowerCase() === shape) && (p.name+" "+p.brand+" "+p.color+" "+p.shape).toLowerCase().includes(query.toLowerCase().trim()));
  $: cartCount = cart.reduce((sum,line)=>sum+line.qty,0);
  $: cartTotal = cart.reduce((sum,line)=>sum+line.product.price*line.qty,0);

  async function loadProducts() {
    loading = true; error = "";
    try {
      const response = await fetch("/api/products");
      if (!response.ok) throw new Error("We couldn't load the collection. Please refresh and try again.");
      products = await response.json();
    } catch (e) { error = e instanceof Error ? e.message : "Unable to load products."; }
    finally { loading = false; }
  }
  onMount(() => { void loadProducts(); });

  function addToCart(product:Product) {
    if (product.stock < 1) return;
    const found = cart.find(line=>line.product.id===product.id);
    cart = found ? cart.map(line=>line.product.id===product.id ? {...line,qty:Math.min(line.qty+1,product.stock)} : line) : [...cart,{product,qty:1}];
    toast = product.name+" added to your bag";
  }
  function removeFromCart(id:number) { cart = cart.filter(line=>line.product.id!==id); }
  async function checkout(event:SubmitEvent) {
    event.preventDefault(); if (!cart.length || ordering) return;
    ordering=true; error=""; confirmation="";
    try {
      const response=await fetch("/api/orders",{method:"POST",headers:{"Content-Type":"application/json"},body:JSON.stringify({...customer,paymentMethod,items:cart.map(line=>({productId:line.product.id,qty:line.qty}))})});
      const data=await response.json();
      if(!response.ok) throw new Error(data.error || "Your order could not be placed.");
      confirmation=`Thank you, ${customer.name}! Order #${data.id} placed. Total: ${money(data.total)}. ${data.message || "Keep your order number to track delivery."}`;
      cart=[]; customer={name:"",phone:"",address:""}; paymentMethod="cash_on_delivery"; await loadProducts();
    } catch(e) { error=e instanceof Error?e.message:"Checkout failed. Please try again."; }
    finally { ordering=false; }
  }
  async function trackOrder(event:SubmitEvent) {
    event.preventDefault(); tracking=true; trackError=""; tracked=null;
    try {
      const params=new URLSearchParams({id:trackId.replace("#","").trim(),phone:trackPhone});
      const response=await fetch("/api/track?"+params);
      const data=await response.json();
      if(!response.ok) throw new Error(data.error || "We couldn't find that order.");
      tracked=data;
    } catch(e) { trackError=e instanceof Error?e.message:"Unable to track order."; }
    finally { tracking=false; }
  }
  const statusSteps=[["new","Received"],["confirmed","Confirmed"],["delivered","Delivered"]];
</script>

<svelte:head>
  <title>Optech — Eyewear for every day</title>
  <meta name="description" content="Shop considered eyewear and sunglasses at Optech. Thoughtfully selected frames, fair prices and easy order tracking." />
  <meta name="theme-color" content="#f5f2eb" />
</svelte:head>

<header class="site-header">
  <a class="brand" href="#top" aria-label="Optech home"><span class="brand-icon">O</span> OPTECH<span class="brand-dot">.</span></a>
  <nav aria-label="Main navigation">
    <a href="#collection">Collection</a>
    <a href="#tracking">Track order</a>
    <a href="#story">Our story</a>
    <a href="#contact">Contact</a>
  </nav>
  <a class="bag-link" href="#bag" aria-label={"Shopping bag, "+cartCount+" items"}>Bag <span>{cartCount}</span></a>
</header>

<main id="top">
  <section class="hero">
    <div class="hero-copy">
      <p class="eyebrow"><span></span> EVERYDAY EYEWEAR · NAIROBI</p>
      <h1>See clearly.<br /><em>Look timeless.</em></h1>
      <p class="hero-intro">Frames that feel like you. Thoughtfully selected eyewear and sunglasses, made for the everyday and priced with care.</p>
      <div class="hero-actions"><a class="button dark" href="#collection">Explore collection <span>↗</span></a><a class="text-link" href="#story">Our approach <span>↓</span></a></div>
      <div class="hero-note"><span class="note-line"></span><span>Style that stays<br />in your rotation.</span></div>
    </div>
    <div class="hero-visual">
      <div class="visual-label">THE FRAME EDIT <span>01 / 06</span></div>
      <img src="/products/rect-brown.jpg" alt="Brown rectangle sunglasses with gold accents" />
      <div class="visual-caption"><span>ESSENTIAL SHAPES</span><span>CURATED BY OPTECH</span></div>
      <div class="visual-stamp">O<br /><small>OPTICS</small></div>
    </div>
  </section>

  <section class="collection section" id="collection">
    <div class="section-heading">
      <div><p class="eyebrow">FIND YOUR FRAME</p><h2>The collection<span>.</span></h2></div>
      <p>From understated classics to statement silhouettes.<br />Find the pair that fits your everyday.</p>
    </div>
    <div class="catalog-tools">
      <label class="search-box"><span>⌕</span><input bind:value={query} placeholder="Search frames, colours…" aria-label="Search frames" /></label>
      <div class="shape-tabs" aria-label="Filter by shape">
        <button class:active={shape==="all"} onclick={()=>shape="all"}>All frames</button>
        <button class:active={shape==="round"} onclick={()=>shape="round"}>Round</button>
        <button class:active={shape==="oval"} onclick={()=>shape="oval"}>Oval</button>
        <button class:active={shape==="rectangle"} onclick={()=>shape="rectangle"}>Rectangle</button>
      </div>
    </div>
    {#if error}<p class="notice error" role="alert">{error}</p>{/if}
    {#if confirmation}<p class="notice success" role="status">{confirmation}</p>{/if}
    {#if loading}<div class="loading">Preparing your collection…</div>
    {:else if visibleProducts.length===0}<div class="empty">No frames match your search. Try another style or clear your search.</div>
    {:else}
      <div class="product-grid">
        {#each visibleProducts as product,i (product.id)}
          <article class="product-card">
            <div class="product-image">
              <span class="product-index">0{i+1}</span>
              <img src={product.image} alt={product.name} loading="lazy" />
              <button class="add-button" onclick={()=>addToCart(product)} disabled={product.stock<1} aria-label={"Add "+product.name+" to bag"}>{product.stock<1?"Sold out":"＋ Add to bag"}</button>
            </div>
            <div class="product-info"><div><h3>{product.name}</h3><p>{product.shape} · {product.color}</p></div><strong>{money(product.price)}</strong></div>
            <p class="product-description">{product.description}</p>
          </article>
        {/each}
      </div>
    {/if}
  </section>

  <section class="order-area section" id="bag">
    <div class="order-intro"><p class="eyebrow">YOUR SELECTION</p><h2>A good fit<br /><em>starts here.</em></h2><p>Review your bag and share your delivery details. We'll get in touch to confirm your order.</p><a class="text-link" href="#tracking">Already ordered? Track it <span>→</span></a></div>
    <aside class="cart-panel">
      <div class="cart-title"><h3>Your bag</h3><span>{cartCount} {cartCount===1?"item":"items"}</span></div>
      {#if cart.length===0}<p class="cart-empty">Your bag is waiting for a favourite frame.</p>
      {:else}
        <ul class="cart-lines">
          {#each cart as line (line.product.id)}
            <li><div><b>{line.product.name}</b><small>Qty {line.qty} · {money(line.product.price)}</small></div><strong>{money(line.product.price*line.qty)}</strong><button class="remove" onclick={()=>removeFromCart(line.product.id)} aria-label={"Remove "+line.product.name}>×</button></li>
          {/each}
        </ul>
        <div class="cart-total"><span>Subtotal</span><strong>{money(cartTotal)}</strong></div>
        <form class="checkout-form" onsubmit={checkout}>
          <input bind:value={customer.name} required autocomplete="name" placeholder="Full name" aria-label="Full name" />
          <input bind:value={customer.phone} required autocomplete="tel" inputmode="tel" placeholder="Phone number" aria-label="Phone number" />
          <input bind:value={customer.address} required autocomplete="street-address" placeholder="Delivery location" aria-label="Delivery location" />
          <label class="payment-choice">Payment method<select bind:value={paymentMethod}><option value="cash_on_delivery">Pay on delivery</option><option value="mpesa">M-Pesa (STK Push)</option></select></label>
          <button class="button dark full" disabled={ordering}>{ordering?"Placing order…":"Place order"} <span>↗</span></button>
        </form>
      {/if}
      {#if error}<p class="form-error" role="alert">{error}</p>{/if}
      <p class="secure-note">Order confirmation by phone · Secure checkout</p>
    </aside>
  </section>

  <section class="tracking section" id="tracking">
    <div class="tracking-copy"><p class="eyebrow">AFTER YOU ORDER</p><h2>On its way<br /><em>to you.</em></h2><p>Check your order's progress using the order number and phone number you used at checkout.</p></div>
    <div class="tracking-form-wrap">
      <form class="tracking-form" onsubmit={trackOrder}>
        <label>Order number<input bind:value={trackId} required inputmode="numeric" placeholder="e.g. 1024" /></label>
        <label>Phone number<input bind:value={trackPhone} required inputmode="tel" placeholder="Your checkout phone" /></label>
        <button class="button dark" disabled={tracking}>{tracking?"Checking…":"Track my order"} <span>→</span></button>
      </form>
      {#if trackError}<p class="form-error" role="alert">{trackError}</p>{/if}
      {#if tracked}
        <div class="tracked-result" role="status"><div class="tracked-top"><b>Order #{tracked.id}</b><strong>{money(tracked.total)}</strong></div>
          {#if tracked.status==="cancelled"}<p class="form-error">This order was cancelled. Please contact us for help.</p>
          {:else}<p class="payment-state">Payment: {tracked.paymentStatus || "Pay on delivery"}</p><div class="progress-steps">{#each statusSteps as step,i}<div class:done={i<=statusSteps.findIndex(s=>s[0]===tracked?.status)}><span>{i<=statusSteps.findIndex(s=>s[0]===tracked?.status)?"✓":i+1}</span>{step[1]}</div>{/each}</div>{/if}
          <ul>{#each tracked.items as item,i}<li>{item.name??("Item "+item.productId)} × {item.qty}</li>{/each}</ul>
        </div>
      {/if}
    </div>
  </section>

  <section class="story section" id="story">
    <div class="story-mark">O<span>.</span></div>
    <div class="story-content"><p class="eyebrow">A LITTLE ABOUT US</p><h2>Good eyewear.<br /><em>No overthinking.</em></h2><p>Optech is a small eyewear shop built around one idea: good-looking glasses shouldn't cost a fortune. We choose frames we'd be happy to wear ourselves and keep the buying process simple.</p><p>Whether it's sunglasses for bright days or clear frames for everyday style, find your favourite, place your order and we'll call to arrange delivery.</p><a class="text-link" href={"mailto:"+shop.email}>Say hello <span>↗</span></a></div>
  </section>
</main>

<footer id="contact">
  <div class="footer-main"><a class="brand footer-brand" href="#top"><span class="brand-icon">O</span> OPTECH<span class="brand-dot">.</span></a><p>Frames for your everyday.<br />Made to feel like you.</p><div class="footer-contact"><span>GET IN TOUCH</span><a href={"tel:"+shop.phone}>{shop.phone}</a><a href={"mailto:"+shop.email}>{shop.email}</a><a href={"https://x.com/"+shop.x} target="_blank" rel="noopener noreferrer">@{shop.x} on X ↗</a></div></div>
  <div class="footer-bottom"><span>© 2026 Optech. All rights reserved.</span><a href="/admin">Owner login ↗</a><span>NAIROBI, KENYA</span></div>
</footer>

{#if toast}<div class="toast" role="status">{toast}<button onclick={()=>toast=""} aria-label="Dismiss">×</button></div>{/if}
