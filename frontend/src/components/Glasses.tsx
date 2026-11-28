const COLORS: Record<string, string> = {
  tortoise: "#8a5a2b", black: "#222", gold: "#c9a227",
  red: "#c0394b", clear: "#7fb6c9", silver: "#9aa5ad",
};

function lens(shape: string, cx: number) {
  const cy = 40;
  switch (shape) {
    case "square": return <rect x={cx - 27} y={cy - 23} width="54" height="46" rx="8" />;
    case "rectangle": return <rect x={cx - 28} y={cy - 19} width="56" height="38" rx="5" />;
    case "aviator":
      return <path d={`M${cx - 28} ${cy - 22}H${cx + 28}Q${cx + 31} ${cy + 8} ${cx + 10} ${cy + 26}Q${cx} ${cy + 30} ${cx - 10} ${cy + 26}Q${cx - 31} ${cy + 8} ${cx - 28} ${cy - 22}Z`} />;
    case "cat-eye":
      return <path d={`M${cx - 28} ${cy - 4}Q${cx - 26} ${cy - 24} ${cx + 4} ${cy - 22}L${cx + 30} ${cy - 27}Q${cx + 31} ${cy + 22} ${cx + 4} ${cy + 24}Q${cx - 24} ${cy + 26} ${cx - 28} ${cy - 4}Z`} />;
    default: return <circle cx={cx} cy={cy} r="28" />;
  }
}

export default function Glasses({ shape, color }: { shape: string; color: string }) {
  const c = COLORS[color] ?? "#555";
  return (
    <svg className="glasses" viewBox="0 0 200 80" role="img" aria-label={`${color} ${shape} glasses`}>
      <g fill="rgba(120,190,230,.22)" stroke={c} strokeWidth="5" strokeLinejoin="round">
        {lens(shape, 55)}
        {lens(shape, 145)}
        <path d="M83 34Q100 24 117 34" fill="none" />
        <path d="M27 36L8 30M173 36L192 30" fill="none" strokeLinecap="round" />
      </g>
      <path className="shine" d="M38 26L52 18" stroke="#fff" strokeWidth="4" strokeLinecap="round" opacity=".7" />
    </svg>
  );
}
