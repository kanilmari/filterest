// stable_endpoint_router.js
// Provides typed wrappers for the small stable API island layered on top of endpoint_router.js.
// Bridges stable auth/admin contracts and the generic pipeline without changing dynamic CRUD callers.
// Exists to start Phase B hybrid migration while keeping most dataset-shaped routes on the plain endpoint router.

import { endpoint_router } from './endpoint_router.js';
import { getStableCandidateRouteDescriptor, getTypedStableRouteDescriptor } from './stable_api_inventory.js';
import { createStableApiClient } from '../../generated/stable_api_client.js';

/** @returns {Promise<import('../../generated/go_contract_types').ApplicationUpdateStatusResponse>} */
export function fetchApplicationUpdateStatus() {
    return endpoint_router('applicationUpdateStatus');
}

/** @param {import('../../generated/go_contract_types').ApplicationUpdateRequest} body
 * @returns {Promise<import('../../generated/go_contract_types').ApplicationUpdateJob>} */
export function requestApplicationUpdate(body) {
    return endpoint_router('applicationUpdateRequest', { method: 'POST', body_data: body });
}

/** @param {string} id
 * @returns {Promise<import('../../generated/go_contract_types').ApplicationUpdateJob>} */
export function fetchApplicationUpdateJob(id) {
    return endpoint_router('applicationUpdateJob', { url_params: { id } });
}

/** @param {string} id
 * @param {import('../../generated/go_contract_types').ApplicationUpdateDecisionRequest} body
 * @returns {Promise<import('../../generated/go_contract_types').ApplicationUpdateDecisionReceipt>} */
export function decideApplicationUpdate(id, body) {
    return endpoint_router('applicationUpdateDecision', { method: 'POST', url_params: { id }, body_data: body });
}

/** @param {import('../../generated/go_contract_types').ApplicationUpdateReauthenticationRequest} body
 * @returns {Promise<import('../../generated/go_contract_types').ApplicationUpdateReauthenticationResponse>} */
export function reauthenticateApplicationUpdate(body) {
    return endpoint_router('applicationUpdateReauthentication', { method: 'POST', body_data: body });
}

/** @typedef {import('../../generated/go_contract_types').AuthModesResponse} AuthModesResponse */
/** @typedef {import('../../generated/go_contract_types').UserPermissionsResponse} UserPermissionsResponse */
/** @typedef {import('../../generated/go_contract_types').FKCacheTriggersResponse} FKCacheTriggersResponse */
/** @typedef {import('../../generated/go_contract_types').FKCacheRefreshRequest} FKCacheRefreshRequest */
/** @typedef {import('../../generated/go_contract_types').FKCacheRefreshResponse} FKCacheRefreshResponse */
/** @typedef {import('../../generated/go_contract_types').DatasetHeaderConfigResponse} DatasetHeaderConfigResponse */
/** @typedef {import('../../generated/go_contract_types').CardVisibilityColumn} CardVisibilityColumn */
/** @typedef {import('../../generated/go_contract_types').CardVisibilityResponse} CardVisibilityResponse */
/** @typedef {import('../../generated/go_contract_types').ChildTabConfigRow} ChildTabConfigRow */
/** @typedef {import('../../generated/go_contract_types').AliasManagementEntry} DatasetAliasManagementEntry */
/** @typedef {import('../../generated/go_contract_types').AliasManagementSnapshot} DatasetAliasManagementSnapshot */
/**
 * @typedef {object} SaveDatasetAliasManagementRequest
 * @property {string} dataset_name
 * @property {string} alias_slug
 */
/**
 * @typedef {object} SaveDatasetAliasManagementResponse
 * @property {string} [status]
 * @property {string} [message]
 * @property {DatasetAliasManagementEntry} [dataset]
 * @property {string} [system_alias_policy_recommendation]
 */
/**
 * @typedef {object} DatasetHeaderConfigSaveResponse
 * @property {string} [status]
 * @property {string} [message]
 * @property {DatasetHeaderConfigResponse} [config]
 */
/**
 * @typedef {object} UpdateCardVisibilityRequest
 * @property {string} table_name
 * @property {string} [card_details_layout]
 * @property {string|null} [card_style_variant]
 * @property {number|null} [card_detail_columns]
 * @property {string} [shared_version] Required when saving appearance fields.
 * @property {string} [version] Required when saving appearance fields.
 * @property {CardVisibilityColumn[]} columns
 */
/**
 * @typedef {object} UpdateCardVisibilityResponse
 * @property {string} [status]
 * @property {string} [message]
 */
/**
 * @typedef {object} SaveChildTabConfigRequest
 * @property {string} parent_table
 * @property {ChildTabConfigRow[]} tabs
 */
/**
 * @typedef {object} SaveChildTabConfigResponse
 * @property {string} [status]
 * @property {string} [message]
 */

/**
 * stable_endpoint_router forwards a stable allowlisted route through the generic pipeline.
 *
 * @template T
 * @param {string} route_name
 * @param {object} [options]
 * @returns {Promise<T>}
 */
export async function stable_endpoint_router(route_name, options = {}) {
    const descriptor = getTypedStableRouteDescriptor(route_name);
    if (!descriptor) {
        throw new Error(`Route "${route_name}" is outside the typed stable API island`);
    }

    return routeThroughManifestBackedDescriptor(route_name, descriptor, options);
}

const manifestBackedStableApiClient = createStableApiClient({
    requestAdapter: routeTypedStableClientRequestThroughEndpointRouter,
});

/**
 * fetchAuthModes returns the stable auth bootstrap payload.
 *
 * @returns {Promise<AuthModesResponse>}
 */
export async function fetchAuthModes() {
    return manifestBackedStableApiClient.fetchAuthModes();
}

/**
 * fetchUserPermissions returns the stable permission cache payload for the current user.
 *
 * @returns {Promise<UserPermissionsResponse>}
 */
export async function fetchUserPermissions() {
    return manifestBackedStableApiClient.fetchUserPermissions();
}

/**
 * fetchAdminVersionInfo returns protected runtime, release-channel, and update details.
 *
 * @param {object} [options]
 * @returns {Promise<{
 *   product_name: string,
 *   app_version: string,
 *   release_channel: string,
 *   artifact_purpose: string,
 *   public_distribution: boolean,
 *   latest_stable_version?: string,
 *   update_status: string,
 *   update_available: boolean,
 *   latest_release_url?: string,
 *   update_checked_at?: string,
 *   refresh_allowed_at?: string,
 *   upstream_check_performed: boolean,
 *   db_version: string,
 *   required_db_version: string,
 *   db_compatible: boolean,
 *   runtime_mode: string
 * }>}
 */
export async function fetchAdminVersionInfo(options = {}) {
    return stable_candidate_endpoint_router('adminVersionInfo', {
        ...options,
        method: 'GET',
    });
}

/**
 * checkAdminVersionInfoAgain requests an administrator-triggered upstream release check.
 * The backend coalesces overlapping requests and applies a short process-wide cooldown.
 *
 * @param {object} [options]
 * @returns {Promise<object>}
 */
export async function checkAdminVersionInfoAgain(options = {}) {
    return stable_candidate_endpoint_router('adminVersionInfo', {
        ...options,
        method: 'POST',
    });
}

/**
 * fetchFKCacheTriggers returns the admin maintenance snapshot for FK cache triggers.
 *
 * @returns {Promise<FKCacheTriggersResponse>}
 */
export async function fetchFKCacheTriggers() {
    return manifestBackedStableApiClient.fetchFKCacheTriggers();
}

/**
 * refreshFKCacheTrigger runs the typed FK cache refresh action for one trigger.
 *
 * @param {FKCacheRefreshRequest} request
 * @returns {Promise<FKCacheRefreshResponse>}
 */
export async function refreshFKCacheTrigger(request) {
    return manifestBackedStableApiClient.refreshFKCacheTrigger(request);
}

/**
 * fetchDatasetAliasManagement returns the admin alias editor snapshot for all datasets.
 *
 * @returns {Promise<DatasetAliasManagementSnapshot>}
 */
export async function fetchDatasetAliasManagement() {
    return stable_candidate_endpoint_router('getDatasetAliasManagement', { suppressErrorToast: true });
}

/**
 * saveDatasetAliasManagement posts one dataset alias update through the candidate wrapper.
 *
 * @param {SaveDatasetAliasManagementRequest} request
 * @returns {Promise<SaveDatasetAliasManagementResponse>}
 */
export async function saveDatasetAliasManagement(request) {
    return stable_candidate_endpoint_router('saveDatasetAliasManagement', {
        body_data: request,
        suppressErrorToast: true,
    });
}

/**
 * fetchDatasetHeaderConfig returns the admin dataset header editor payload for one dataset.
 *
 * @param {string} datasetName
 * @returns {Promise<DatasetHeaderConfigResponse>}
 */
export async function fetchDatasetHeaderConfig(datasetName) {
    return stable_candidate_endpoint_router('getDatasetHeaderConfig', {
        url_params: datasetName,
    });
}

/**
 * saveDatasetHeaderConfig posts the multipart dataset header editor payload.
 *
 * @param {FormData} formData
 * @returns {Promise<DatasetHeaderConfigSaveResponse>}
 */
export async function saveDatasetHeaderConfig(formData) {
    return stable_candidate_endpoint_router('saveDatasetHeaderConfig', {
        body_data: formData,
    });
}

/**
 * fetchCardVisibility returns one table's card visibility configuration payload.
 *
 * @param {string} tableName
 * @returns {Promise<CardVisibilityResponse | CardVisibilityColumn[]>}
 */
export async function fetchCardVisibility(tableName) {
    return stable_candidate_endpoint_router('getCardVisibility', {
        url_params: tableName,
    });
}

/**
 * saveCardVisibility posts the admin card visibility update payload.
 * columns[].show_key_on_card_override is optional boolean|null: null inherits;
 * omission preserves storage, while show_key_on_card remains the effective read value.
 *
 * @param {UpdateCardVisibilityRequest} request
 * @returns {Promise<UpdateCardVisibilityResponse>}
 */
export async function saveCardVisibility(request) {
    return stable_candidate_endpoint_router('updateCardVisibility', {
        body_data: request,
    });
}

/** Saves only nullable presentation overrides; no column configuration is replayed. */
export async function saveDatasetCardPresentation(request) {
    return stable_candidate_endpoint_router('updateCardVisibility', {
        body_data: { ...request, scope: 'dataset_presentation' },
    });
}

/** Saves tab-owned values and sparse default overrides with both loaded revisions.
 * @param {import('../../generated/go_contract_types').DatasetAppearanceRequest} request
 * @returns {Promise<import('../../generated/go_contract_types').DatasetAppearanceResponse>}
 */
export async function saveDatasetAppearance(request) {
    return stable_candidate_endpoint_router('adminDatasetAppearance', { method: 'POST', body_data: request });
}

/** Returns the safe filesystem symbol list and current dataset/field assignments. */
export async function fetchAdminSymbols() {
    return stable_candidate_endpoint_router('adminSymbols', { method: 'GET' });
}

/** Assigns one registered icon key to one dataset or field metadata row. */
export async function saveAdminSymbolAssignment(request) {
    return stable_candidate_endpoint_router('adminSymbols', {
        method: 'POST',
        body_data: request,
    });
}

/**
 * Returns the explicit administrator-only UI feature-flag allowlist.
 *
 * @returns {Promise<{ view_admin_cover_image_test_palette: boolean }>}
 */
export async function fetchAdminUIFeatureFlags(options = {}) {
    return stable_candidate_endpoint_router('adminUiFeatureFlags', options);
}

/** Returns public site values, defaults and the article timestamp setting.
 * @returns {Promise<import('../../generated/go_contract_types').SitePresentationSettingsResponse>}
 */
export async function fetchSitePresentationSettings() {
    return stable_candidate_endpoint_router('sitePresentationSettings');
}

/** Returns the administrator-editable site presentation settings. */
export async function fetchAdminSitePresentationSettings() {
    return stable_candidate_endpoint_router('adminSitePresentationSettings', {
        method: 'GET',
    });
}

/** Patches site-owned appearance with a loaded revision; omitted timestamp is retained.
 * @param {import('../../generated/go_contract_types').SitePresentationSettingsPatch} request
 * @returns {Promise<import('../../generated/go_contract_types').SitePresentationSettingsResponse>}
 */
export async function saveAdminSitePresentationSettings(request) {
    return stable_candidate_endpoint_router('adminSitePresentationSettings', {
        method: 'POST',
        body_data: request,
    });
}

/**
 * fetchChildTabConfig returns the legacy-named child-tab editor payload for one parent table.
 * The payload drives reverse-FK "referring tab" UI copy even though the route name stays stable.
 *
 * @param {string} tableName
 * @returns {Promise<ChildTabConfigRow[]>}
 */
export async function fetchChildTabConfig(tableName) {
    return stable_candidate_endpoint_router('getChildTabConfig', {
        url_params: tableName,
    });
}

/**
 * saveChildTabConfig posts the legacy-named child-tab editor payload for one parent table.
 * The request configures reverse-FK "referring tabs" while preserving the established route contract.
 *
 * @param {SaveChildTabConfigRequest} request
 * @returns {Promise<SaveChildTabConfigResponse>}
 */
export async function saveChildTabConfig(request) {
    return stable_candidate_endpoint_router('saveChildTabConfig', {
        body_data: request,
    });
}

/** Save one sorting default owned by the authenticated user. */
export async function savePersonalDatasetSortDefault(request) {
    return stable_candidate_endpoint_router('savePersonalDatasetSortDefault', {
        body_data: request,
    });
}

/** Save an administrator-selected personal or site-wide sorting default. */
export async function saveDatasetSortDefault(request) {
    return stable_candidate_endpoint_router('saveDatasetSortDefault', {
        body_data: request,
    });
}

/** Remove the authenticated user's own saved sorting default. */
export async function deletePersonalDatasetSortDefault(request) {
    return stable_candidate_endpoint_router('deletePersonalDatasetSortDefault', {
        body_data: request,
    });
}

/** Remove an administrator-selected personal or site-wide sorting default. */
export async function deleteDatasetSortDefault(request) {
    return stable_candidate_endpoint_router('deleteDatasetSortDefault', {
        body_data: request,
    });
}

/** Load effective and reusable field collections for one dataset view. */
export async function getViewFieldSets(dataset, viewKey) {
    const query = new URLSearchParams({ dataset, view_key: viewKey });
    return stable_candidate_endpoint_router('getViewFieldSets', {
        url_params: `?${query.toString()}`,
    });
}

/** Read dataset-level initial disclosure defaults for classic or image-first articles. */
export async function getArticleSectionDefaults(dataset, presentationKey) {
    const query = new URLSearchParams({ dataset, presentation_key: presentationKey });
    return stable_candidate_endpoint_router('getArticleSectionDefaults', {
        method: 'GET', url_params: `?${query.toString()}`,
    });
}

/** Save a section boolean patch or reset only the selected article presentation. */
export async function saveArticleSectionDefaults(request) {
    return stable_candidate_endpoint_router('saveArticleSectionDefaults', {
        method: 'POST', body_data: request,
    });
}

/** Save current visible fields as a named personal collection and activate it. */
export async function savePersonalViewFieldSet(request) {
    return stable_candidate_endpoint_router('savePersonalViewFieldSet', { body_data: request });
}

/** Activate an existing personal or shared collection for the current user. */
export async function assignPersonalViewFieldSet(request) {
    return stable_candidate_endpoint_router('assignPersonalViewFieldSet', { body_data: request });
}

/** Remove the current user's assignment so the site/default layer is inherited. */
export async function resetPersonalViewFieldSet(request) {
    return stable_candidate_endpoint_router('resetPersonalViewFieldSet', { body_data: request });
}

/** Delete one collection owned by the current user. */
export async function deletePersonalViewFieldSet(request) {
    return stable_candidate_endpoint_router('deletePersonalViewFieldSet', { body_data: request });
}

/** Save current fields as a shared collection and activate it as the site default. */
export async function saveSiteViewFieldSet(request) {
    return stable_candidate_endpoint_router('saveSiteViewFieldSet', { body_data: request });
}

/** Activate an existing shared collection as the administrator-managed site default. */
export async function assignSiteViewFieldSet(request) {
    return stable_candidate_endpoint_router('assignSiteViewFieldSet', { body_data: request });
}

/** Remove selected administrator-managed site or group assignments. */
export async function resetSharedViewFieldSet(request) {
    return stable_candidate_endpoint_router('resetSharedViewFieldSet', { body_data: request });
}

/** Delete one shared collection through the administrator-only route. */
export async function deleteSharedViewFieldSet(request) {
    return stable_candidate_endpoint_router('deleteSharedViewFieldSet', { body_data: request });
}

/**
 * stable_candidate_endpoint_router forwards one manifest-backed candidate route through the
 * generic pipeline without widening the typed stable allowlist.
 *
 * @template T
 * @param {string} route_name
 * @param {object} [options]
 * @returns {Promise<T>}
 */
async function stable_candidate_endpoint_router(route_name, options = {}) {
    const descriptor = getStableCandidateRouteDescriptor(route_name);
    if (!descriptor) {
        throw new Error(`Route "${route_name}" is outside the stable candidate API set`);
    }

    return routeThroughManifestBackedDescriptor(route_name, descriptor, options);
}

/**
 * routeTypedStableClientRequestThroughEndpointRouter keeps the generated stable client on the
 * existing API pipeline by translating its normalized request metadata back into endpoint_router.
 *
 * @param {import('../../generated/stable_api_client').StableApiClientRequestContext} request
 * @returns {Promise<unknown>}
 */
function routeTypedStableClientRequestThroughEndpointRouter(request) {
    const routerOptions = { method: request.method };
    if (request.body !== null && request.body !== undefined) {
        routerOptions.body_data = request.body;
    }

    return endpoint_router(request.routeName, routerOptions);
}

/**
 * routeThroughManifestBackedDescriptor applies manifest-backed method defaults and mismatch checks
 * before delegating the request to the generic endpoint router.
 *
 * @template T
 * @param {string} routeName
 * @param {{ methods?: readonly string[] }} descriptor
 * @param {object} [options]
 * @returns {Promise<T>}
 */
function routeThroughManifestBackedDescriptor(routeName, descriptor, options = {}) {
    const resolvedMethod = resolveManifestBackedRouteMethod(routeName, descriptor, options.method);
    const routerOptions = resolvedMethod
        ? { ...options, method: resolvedMethod }
        : { ...options };

    return /** @type {Promise<T>} */ (endpoint_router(routeName, routerOptions));
}

/**
 * resolveManifestBackedRouteMethod applies the manifest-backed default method for stable routes
 * and rejects explicit mismatches before the request reaches the generic pipeline.
 *
 * @param {string} routeName
 * @param {{ methods?: readonly string[] }} descriptor
 * @param {string | undefined} requestedMethod
 * @returns {string | undefined}
 */
function resolveManifestBackedRouteMethod(routeName, descriptor, requestedMethod) {
    const declaredMethods = Array.isArray(descriptor.methods) ? descriptor.methods : [];
    const requestMethods = declaredMethods.filter((method) => method !== 'HEAD');

    if (!requestedMethod) {
        if (requestMethods.length === 1) {
            return requestMethods[0];
        }
        return undefined;
    }

    const normalizedMethod = requestedMethod.toUpperCase();
    if (declaredMethods.length > 0 && !declaredMethods.includes(normalizedMethod)) {
        throw new Error(
            `Route "${routeName}" only allows method(s): ${declaredMethods.join(', ')}`
        );
    }

    return normalizedMethod;
}
