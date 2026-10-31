import { ChevronDown, ChevronUp } from "lucide-react";

interface DurationInputProps {
  label: string;
  value: number;
  max: number;
  onChange: (value: number) => void;
}

export function DurationInput({ label, value, max, onChange }: DurationInputProps) {
  const change = (next: number) => onChange(Math.min(max, Math.max(0, next)));

  return (
    <div className="duration-field">
      <button type="button" aria-label={`${label} artır`} onClick={() => change(value + 1)}>
        <ChevronUp size={17} />
      </button>
      <input
        aria-label={label}
        type="number"
        min="0"
        max={max}
        value={String(value).padStart(2, "0")}
        onChange={(event) => change(Number(event.target.value) || 0)}
      />
      <span>{label}</span>
      <button type="button" aria-label={`${label} azalt`} onClick={() => change(value - 1)}>
        <ChevronDown size={17} />
      </button>
    </div>
  );
}
