import { SHOP } from "../config";

export default function Contact() {
  return (
    <section id="contact" className="contact">
      <h2>Get in touch</h2>
      <p className="muted">Questions about a frame, your order or lenses? We'd love to hear from you.</p>
      <div className="contact-grid">
        <a className="contact-card" href={`tel:${SHOP.phone}`}>
          <span className="ico">i.</span><b>Call</b><span>{SHOP.phone}</span>
        </a>
        <a className="contact-card" href={`mailto:${SHOP.email}`}>
          <span className="ico">ii.</span><b>Write</b><span>{SHOP.email}</span>
        </a>
        <a className="contact-card" href={`https://x.com/${SHOP.twitterHandle}`} target="_blank" rel="noopener noreferrer">
          <span className="ico">iii.</span><b>Follow</b><span>@{SHOP.twitterHandle}</span>
        </a>
      </div>
    </section>
  );
}
