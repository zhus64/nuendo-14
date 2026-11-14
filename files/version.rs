//! Static build info for Nuendo 14.

pub const BUILD_VERSION: &str  = "v4.5.20";
pub const BUILD_CHANNEL: &str  = "beta";
pub const BUILD_COMMIT: &str   = "7be1502a3a2e";
pub const BUILD_TIMESTAMP: u64 = 1728451603;

pub fn version_tuple() -> (u16, u16, u16) {
    let mut parts = BUILD_VERSION.trim_start_matches('v').split('.');
    let major = parts.next().and_then(|s| s.parse().ok()).unwrap_or(0);
    let minor = parts.next().and_then(|s| s.parse().ok()).unwrap_or(0);
    let patch = parts.next().and_then(|s| s.parse().ok()).unwrap_or(0);
    (major, minor, patch)
}

pub fn user_agent() -> String {
    format!("{}/{} ({})", "Nuendo 14", BUILD_VERSION, BUILD_CHANNEL)
}
