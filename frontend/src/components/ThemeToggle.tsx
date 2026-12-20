import { Moon, Sun } from "lucide-react";
import { useTheme } from "../lib/theme";
import { IconButton } from "./ui";

export function ThemeToggle({ className }: { className?: string }) {
  const { resolved, setPreference } = useTheme();
  const dark = resolved === "dark";
  return (
    <IconButton
      label={dark ? "切换到浅色模式" : "切换到深色模式"}
      title={dark ? "切换到浅色模式" : "切换到深色模式"}
      icon={dark ? Sun : Moon}
      variant="ghost"
      size="md"
      className={className}
      onClick={() => setPreference(dark ? "light" : "dark")}
    />
  );
}
