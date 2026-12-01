// maintenance_browsing.js
// Reads the server-rendered frozen-browsing notice for optional browser work.
// This is presentation state only; HTTP admission and PostgreSQL enforce safety.
export function isMaintenanceBrowsing() {
    return typeof document !== 'undefined'
        && document.querySelector('.maintenance-browsing-banner') !== null;
}
