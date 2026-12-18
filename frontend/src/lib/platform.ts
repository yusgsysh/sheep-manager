interface ShellWindow extends Window {
  AndroidAPI?: unknown;
  Capacitor?: { isNativePlatform?: () => boolean };
}

/** True inside the Android APK shell, where the app is already embedded. */
export function isAndroidShell(): boolean {
  if (typeof window === "undefined") return false;
  const shell = window as ShellWindow;
  if (shell.AndroidAPI) return true;
  try {
    return shell.Capacitor?.isNativePlatform?.() === true;
  } catch {
    return false;
  }
}
