const LOOPBACK_HOSTNAMES = new Set(["localhost", "127.0.0.1", "::1", "[::1]"]);

export function isLocalDevelopmentRequest(
  nodeEnv: string | undefined,
  hostname: string,
): boolean {
  return nodeEnv === "development" && LOOPBACK_HOSTNAMES.has(hostname.toLowerCase());
}

export function safeLocalReturnTo(value: string | null, fallback = "/evolution"): string {
  return value?.startsWith("/") && !value.startsWith("//") ? value : fallback;
}
