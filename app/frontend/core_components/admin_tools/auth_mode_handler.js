// auth_mode_handler.js
// Manages authentication state and route permissions on the frontend.
// Bridges the auth-modes endpoint with localStorage and DOM visibility toggles.
// Exists to centralize permission-checking logic consumed across the frontend.
import { fetchAuthModes, fetchUserPermissions } from "../endpoints/stable_endpoint_router.js";
import { hasRoutePermission } from "../route_permission_checker.js";
import { synchronizeThemePreferenceForAuthState } from "../theme.js";
import { acceptSessionIdentity, getSessionGeneration, invalidateSessionGeneration, subscribeToSessionGeneration } from '../auth/session_generation_store.js';
import { beginFrontPageAvailabilityRequest, resetFrontPageAvailability, setFrontPageAvailability } from '../front_page/front_page_availability.js';
import { setCategoryFilterButtonWidthMode } from '../filterbar/filter_list/category_filter_button_width_mode.js';
import { setCookieConsentSiteSettings } from '../cookie_consent/cookie_consent_site_settings.js';
import { purgeRetiredBrowserData } from '../state_stores/browser_data_policy.js';
// Also registers the resets for a session that ends while the page is open (K114).
import { noteAuthModesAnswer } from '../auth/session_end_reset.js';

// Use the existing session invalidation channel; route sets stay local to this
// tab and are replaced only by its authoritative bootstrap, never merged.
subscribeToSessionGeneration(reason => {
    if (['bootstrap', 'login', 'logout', 'expiry', 'session-change', 'session-invalidated'].includes(reason)) {
        sessionStorage.removeItem('user_permissions');
        resetFrontPageAvailability();
    }
});

export async function setAuthModes() {
    invalidateSessionGeneration({ reason: 'bootstrap', revalidate: false });
    const generation = getSessionGeneration();
    sessionStorage.removeItem('user_permissions');
    const homeRevision = beginFrontPageAvailabilityRequest();
    // Startup security checks need this response's identity, never a persisted
    // button state left by an earlier sign-in when the current request fails.
    let bootButtonState;
    try {
        const data = await fetchAuthModes();
        if (generation !== getSessionGeneration()) return;
        setCategoryFilterButtonWidthMode(data?.category_filter_button_width_mode);
        setCookieConsentSiteSettings(data?.cookie_consent);

        if (data && ['login', 'logout'].includes(data.needs_button)) {
            bootButtonState = data.needs_button;
            // K114: a session that ended while the reader was away leaves no more
            // behind than signing out. Runs before this load writes or restores
            // anything; dataset tabs and their state are restored after this call.
            purgeRetiredBrowserData();
            noteAuthModesAnswer(data.needs_button);
            localStorage.setItem("button_state", data.needs_button);

            // These flags describe site policy, not whether this browser is signed in.
            // Missing fields from an older server reset stale values to compatible defaults.
            localStorage.setItem('show_login_button', String(data.show_login_button !== false));
            localStorage.setItem('only_admin_can_login', String(data.only_admin_can_login === true));

            // Store registration_enabled flag for tab visibility
            if (typeof data.registration_enabled === 'boolean') {
                localStorage.setItem('registration_enabled', String(data.registration_enabled));
            }

            if (typeof data.login_required_for_browse === 'boolean') {
                localStorage.setItem('login_required_for_browse', String(data.login_required_for_browse));
            } else {
                localStorage.removeItem('login_required_for_browse');
            }

            // Home availability does not depend on the later permissions/theme
            // requests succeeding. Retained dataset headers need this policy now.
            setFrontPageAvailability(data, homeRevision);

            // Auth modes confirms guests directly. Signed-in choices stay
            // pending until an existing profile/Home response names the viewer;
            // ownership verification must add no startup request.
            if (data.needs_button === 'login') acceptSessionIdentity(1, generation);

            await synchronizeThemePreferenceForAuthState(data.needs_button === "logout");
            if (generation !== getSessionGeneration()) return;

            // Authenticated permissions retain their existing endpoint. Guest UI
            // grants arrive with auth modes, before main/post-auth render articles.
            let permissionSnapshotVerified = false;
            if (data.needs_button === "logout") {
                try {
                    const permData = await fetchUserPermissions();
                    if (generation !== getSessionGeneration()) return;
                    if (permData && Array.isArray(permData.endpoints) && permData.endpoints.every(route => typeof route === 'string')) {
                        sessionStorage.setItem(
                            "user_permissions",
                            JSON.stringify(permData.endpoints)
                        );
                        permissionSnapshotVerified = true;
                    } else {
                        console.warn("Virhe käyttäjäoikeuksien haussa: endpoints-taulukkoa ei saatu");
                        sessionStorage.removeItem("user_permissions");
                    }
                } catch (permErr) {
                    if (generation !== getSessionGeneration()) return;
                    console.warn("Virhe käyttäjäoikeuksien haussa:", permErr);
                    sessionStorage.removeItem("user_permissions");
                }
            } else {
                if (Array.isArray(data.guest_ui_endpoints)
                    && data.guest_ui_endpoints.every(route => typeof route === 'string' && route.startsWith('/ui/'))) {
                    sessionStorage.setItem('user_permissions', JSON.stringify(data.guest_ui_endpoints));
                    permissionSnapshotVerified = true;
                }
            }
            // Failed/malformed reads must leave denied live updates stopped.
            if (permissionSnapshotVerified) window.dispatchEvent(new CustomEvent('routePermissionsRefreshed'));
        } else {
            console.warn("needs_button tietoa ei saatu tai se ei ole merkkijono.");
        }


    } catch (err) {
        console.warn("Virhe auth modes -tarkistuksessa:", err);
    }
    return bootButtonState;
}

export { hasRoutePermission };

// Palauttaa "login" tai "logout" (tai heittää virheen, jos arvoa ei ole)
export function getButtonState() {
    const buttonState = localStorage.getItem("button_state");
    if (!buttonState) {
        throw new Error("button_state not found in localStorage");
    }
    return buttonState; // "login" tai "logout"
}
