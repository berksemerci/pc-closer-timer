import type { LucideIcon } from "lucide-react";

interface ActionCardProps {
  icon: LucideIcon;
  title: string;
  description: string;
  active: boolean;
  tone: "cyan" | "violet" | "amber";
  onClick: () => void;
}

export function ActionCard({
  icon: Icon,
  title,
  description,
  active,
  tone,
  onClick,
}: ActionCardProps) {
  return (
    <button
      type="button"
      className={`action-card ${active ? "is-active" : ""}`}
      data-tone={tone}
      onClick={onClick}
      aria-pressed={active}
    >
      <span className="action-icon">
        <Icon size={21} strokeWidth={1.9} />
      </span>
      <span className="action-copy">
        <strong>{title}</strong>
        <small>{description}</small>
      </span>
      <span className="selection-dot" />
    </button>
  );
}
