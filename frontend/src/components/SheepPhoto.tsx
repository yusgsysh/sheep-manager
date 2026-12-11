import { useEffect, useState } from "react";
import { useQuery } from "@tanstack/react-query";
import { fetchPhoto, fetchPhotoThumbnail, getAccessToken } from "../lib/api/client";
import { cn } from "./ui";

/**
 * A private photo loaded with the bearer token. Lists and grids use the
 * generated 512px WebP thumbnail; detail heroes can request the original.
 * Object URLs belong to the mounted image and are revoked on change/unmount.
 */
export function SheepPhoto({
  photoId,
  alt,
  className,
  fallback,
  variant = "thumbnail",
}: {
  photoId?: string | null;
  alt?: string;
  className?: string;
  fallback?: string;
  variant?: "thumbnail" | "full";
}) {
  const token = getAccessToken();
  const [objectUrl, setObjectUrl] = useState<string | null>(null);
  const { data, isError } = useQuery({
    queryKey: ["photo", photoId, variant, token],
    queryFn: () => (variant === "thumbnail" ? fetchPhotoThumbnail(photoId!) : fetchPhoto(photoId!)),
    enabled: Boolean(photoId && token),
    staleTime: 5 * 60_000,
    gcTime: 30 * 60_000,
  });

  useEffect(() => {
    if (!data) {
      setObjectUrl(null);
      return;
    }
    const url = URL.createObjectURL(data);
    setObjectUrl(url);
    return () => URL.revokeObjectURL(url);
  }, [data]);

  if (!photoId || isError || !objectUrl) {
    return (
      <div
        className={cn("flex items-center justify-center bg-brand-50 text-2xl text-brand-700/70", className)}
        aria-hidden={!photoId}
      >
        {fallback ?? "🐑"}
      </div>
    );
  }
  return <img src={objectUrl} alt={alt ?? "羊只照片"} className={cn("object-cover bg-stone-100", className)} loading="lazy" />;
}
