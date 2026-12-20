import { ArrowLeft } from "lucide-react";
import { useLocation, useNavigate } from "react-router-dom";
import { cn } from "./ui";

/**
 * Returns to the previous in-app page so filters and list context survive,
 * falling back to a sensible parent route when the page was opened directly.
 */
export function BackButton({
  fallback,
  label = "返回",
  className,
}: {
  fallback: string;
  label?: string;
  className?: string;
}) {
  const navigate = useNavigate();
  const location = useLocation();

  function goBack() {
    const index = (window.history.state as { idx?: number } | null)?.idx ?? 0;
    if (index > 0 && location.key !== "default") {
      navigate(-1);
      return;
    }
    navigate(fallback, { replace: true });
  }

  return (
    <button
      type="button"
      onClick={goBack}
      className={cn(
        "-ml-2 flex h-10 w-10 shrink-0 items-center justify-center rounded-xl text-muted transition-colors hover:bg-subtle hover:text-ink",
        className,
      )}
      aria-label={label}
      title={label}
    >
      <ArrowLeft className="h-5 w-5" />
    </button>
  );
}
