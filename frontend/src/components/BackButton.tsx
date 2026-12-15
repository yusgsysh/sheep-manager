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
      className={cn("-ml-2 rounded-full p-2 text-stone-500 transition hover:bg-white hover:text-stone-900", className)}
      aria-label={label}
    >
      <ArrowLeft className="h-5 w-5" />
    </button>
  );
}
