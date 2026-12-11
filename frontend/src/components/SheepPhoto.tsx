import { useQuery } from "@tanstack/react-query";
import { fetchPhoto, getAccessToken } from "../lib/api/client";
import { cn } from "./ui";

/** A private photo loaded with the bearer token and rendered from an object URL. */
export function SheepPhoto({
  photoId,
  alt,
  className,
  fallback,
}: {
  photoId?: string | null;
  alt?: string;
  className?: string;
  fallback?: string;
}) {
  const token = getAccessToken();
  const { data, isError } = useQuery({
    queryKey: ["photo", photoId, token],
    queryFn: () => fetchPhoto(photoId!),
    enabled: Boolean(photoId && token),
    staleTime: Infinity,
    gcTime: 30 * 60_000,
  });

  if (!photoId || isError || !data) {
    return (
      <div
        className={cn(
          "flex items-center justify-center bg-emerald-50 text-2xl text-emerald-700/70",
          className,
        )}
        aria-hidden={!photoId}
      >
        {fallback ?? "🐑"}
      </div>
    );
  }
  return <img src={data.url} alt={alt ?? "羊只照片"} className={cn("object-cover bg-slate-100", className)} loading="lazy" />;
}
