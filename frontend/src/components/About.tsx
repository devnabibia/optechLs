import { ABOUT } from "../config";

export default function About() {
  return (
    <section id="about" className="about">
      <h2>{ABOUT.title}</h2>
      <p className="about-intro">{ABOUT.intro}</p>
      <p className="muted about-story">{ABOUT.story}</p>
      <div className="about-grid">
        {ABOUT.values.map((v, i) => (
          <div className="about-card" key={v.title} style={{ animationDelay: `${i * 90}ms` }}>
            <span className="ico">{v.icon}</span>
            <h3>{v.title}</h3>
            <p>{v.text}</p>
          </div>
        ))}
      </div>
    </section>
  );
}
