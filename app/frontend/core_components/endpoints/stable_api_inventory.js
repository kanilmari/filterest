// stable_api_inventory.js
// Inventories the current typed stable API island plus the surrounding route categories.
// Bridges backend route manifest data and frontend callers with an audited, fully-covered map.
// Exists to keep Phase B route typing focused on auth/admin/permissions/maintenance endpoints only.

import {
    getBackendRouteManifestEntry,
    getPreferredBackendRouteScenario,
} from './backend_route_manifest_reader.js';

/**
 * @typedef {'public' | 'login_only' | 'admin' | 'default' | 'custom'} StableRouteAccessProfile
 */

/**
 * @typedef {object} ManifestBackedRouteDescriptor
 * @property {string} routeName
 * @property {string} handlerName
 * @property {string} backendPath
 * @property {StableRouteAccessProfile} accessProfile
 * @property {readonly string[]} availableScenarios
 * @property {readonly string[]} methods
 * @property {string | null} methodSource
 */

/**
 * @typedef {ManifestBackedRouteDescriptor & {
 *   requestShape: string,
 *   responseShape: string,
 *   whyStable: string,
 * }} StableApiRouteDescriptor
 */

const TYPED_STABLE_ROUTE_SPECS = Object.freeze({
    authAndPermissions: Object.freeze([
        {
            routeName: 'fetchAuthModes',
            handlerName: 'auth.GetAuthModesHandler',
            requestShape: 'GET',
            responseShape: 'AuthModesResponse',
            whyStable: 'Small startup contract with fixed button-state and registration fields.',
        },
        {
            routeName: 'fetchUserPermissions',
            handlerName: 'auth.UserPermissionsHandler',
            requestShape: 'GET',
            responseShape: 'UserPermissionsResponse',
            whyStable: 'Fixed array payload used to seed the frontend permission cache.',
        },
    ]),
    adminMaintenance: Object.freeze([
        {
            routeName: 'fkCacheTriggers',
            handlerName: 'system_table_tools.ListFKCacheTriggersHandler',
            requestShape: 'GET',
            responseShape: 'FKCacheTriggersResponse',
            whyStable: 'Admin maintenance report with explicit Go request/response structs already in place.',
        },
        {
            routeName: 'fkCacheRefresh',
            handlerName: 'system_table_tools.RefreshFKCacheHandler',
            requestShape: 'FKCacheRefreshRequest',
            responseShape: 'FKCacheRefreshResponse',
            whyStable: 'Admin maintenance action with explicit Go request/response structs already in place.',
        },
    ]),
});

const STABLE_CANDIDATE_ROUTE_SPECS = Object.freeze({
	applicationUpdates: Object.freeze([
		{ routeName: 'applicationUpdateStatus', handlerName: 'application_updates.StatusHandler' },
		{ routeName: 'applicationUpdateRequest', handlerName: 'application_updates.RequestHandler' },
		{ routeName: 'applicationUpdateJob', handlerName: 'application_updates.JobHandler' },
		{ routeName: 'applicationUpdateDecision', handlerName: 'application_updates.DecisionHandler' },
		{ routeName: 'applicationUpdateReauthentication', handlerName: 'application_updates.ReauthenticationHandler' },
	]),
    sitePresentation: Object.freeze([
        { routeName: 'sitePresentationSettings', handlerName: 'system_table_tools.GetSitePresentationSettingsHandler' },
        { routeName: 'adminDatasetAppearance', handlerName: 'system_table_tools.AdminDatasetAppearanceHandler' },
        { routeName: 'adminSitePresentationSettings', handlerName: 'system_table_tools.AdminSitePresentationSettingsHandler' },
    ]),
    adminConfiguration: Object.freeze([
        { routeName: 'datasetDefaultView', handlerName: 'system_table_tools.DatasetDefaultViewHandler' },
        { routeName: 'adminDatasetUiVisibility', handlerName: 'system_table_tools.AdminDatasetUIVisibilityHandler' },
        { routeName: 'getDatasetAliasManagement', handlerName: 'router.GetDatasetAliasManagementHandler' },
        { routeName: 'saveDatasetAliasManagement', handlerName: 'router.SaveDatasetAliasManagementHandler' },
        { routeName: 'articlePresentations', handlerName: 'system_table_tools.ArticlePresentationsHandler' },
        { routeName: 'getArticleSectionDefaults', handlerName: 'system_table_tools.GetArticleSectionDefaultsHandler' },
        { routeName: 'saveArticleSectionDefaults', handlerName: 'system_table_tools.SaveArticleSectionDefaultsHandler' },
        { routeName: 'getCardVisibility', handlerName: 'system_table_tools.GetCardVisibilityHandler' },
        { routeName: 'updateCardVisibility', handlerName: 'system_table_tools.UpdateCardVisibilityHandler' },
        { routeName: 'getDatasetHeaderConfig', handlerName: 'system_table_tools.GetDatasetHeaderConfigHandler' },
        { routeName: 'saveDatasetHeaderConfig', handlerName: 'system_table_tools.SaveDatasetHeaderConfigHandler' },
        { routeName: 'adminUserAuthentication', handlerName: 'auth.AdminUserAuthenticationHandler' },
        { routeName: 'adminLangKey', handlerName: 'lang.AdminLangKeyHandler' },
        { routeName: 'adminSymbols', handlerName: 'symbol_registry.AdminHandler' },
        { routeName: 'adminUiFeatureFlags', handlerName: 'system_table_tools.GetAdminUIFeatureFlagsHandler' },
        { routeName: 'adminRowGroups', handlerName: 'system_table_tools.AdminRowGroupsHandler' },
        { routeName: 'adminRowGroupMemberships', handlerName: 'system_table_tools.AdminRowGroupMembershipsHandler' },
        { routeName: 'adminRowAccessRules', handlerName: 'system_table_tools.AdminRowAccessRulesHandler' },
        { routeName: 'getChildTabConfig', handlerName: 'system_table_tools.GetChildTabConfigHandler' },
        { routeName: 'saveChildTabConfig', handlerName: 'system_table_tools.SaveChildTabConfigHandler' },
        { routeName: 'setCurrentProjectFolder', handlerName: 'dtt_system_table_folders.HandleSetCurrentProjectFolder' },
        { routeName: 'saveDatasetSortDefault', handlerName: 'system_table_tools.SaveDatasetSortDefaultHandler' },
        { routeName: 'deleteDatasetSortDefault', handlerName: 'system_table_tools.DeleteDatasetSortDefaultHandler' },
        { routeName: 'saveSiteViewFieldSet', handlerName: 'system_table_tools.SaveSiteViewFieldSetHandler' },
        { routeName: 'assignSiteViewFieldSet', handlerName: 'system_table_tools.AssignSiteViewFieldSetHandler' },
        { routeName: 'resetSharedViewFieldSet', handlerName: 'system_table_tools.ResetSharedViewFieldSetHandler' },
        { routeName: 'deleteSharedViewFieldSet', handlerName: 'system_table_tools.DeleteSharedViewFieldSetHandler' },
    ]),
    adminMaintenance: Object.freeze([
        { routeName: 'adminVersionInfo', handlerName: 'router.adminVersionInfoHandler' },
        { routeName: 'saveOpenAIAPIKey', handlerName: 'router.saveOpenAIAPIKeyHandler' },
        { routeName: 'saveProviderAPIKey', handlerName: 'router.saveProviderAPIKeyHandler' },
        { routeName: 'checkDbConsistency', handlerName: 'system_table_tools.CheckDatabaseConsistencyHandler' },
        { routeName: 'fixDbConsistency', handlerName: 'system_table_tools.FixDatabaseConsistencyHandler' },
        { routeName: 'checkJsonColumns', handlerName: 'devtools.CheckJsonInTextColumnsHandler' },
        { routeName: 'checkMediaTables', handlerName: 'system_table_tools.CheckMediaTableFoldersHandler' },
        { routeName: 'archiveMediaTables', handlerName: 'system_table_tools.ArchiveMediaTableFoldersHandler' },
        { routeName: 'checkArchivedMediaTables', handlerName: 'system_table_tools.CheckArchivedMediaTableFoldersHandler' },
        { routeName: 'checkMediaRows', handlerName: 'system_table_tools.CheckMediaRowFoldersHandler' },
        { routeName: 'checkMediaSubfolders', handlerName: 'system_table_tools.CheckMediaSubfoldersHandler' },
        { routeName: 'fixMediaSubfolders', handlerName: 'system_table_tools.FixMediaSubfoldersHandler' },
        { routeName: 'pruneArchivedMediaTables', handlerName: 'system_table_tools.PruneArchivedMediaTableFoldersHandler' },
        { routeName: 'getFilterbarSectionLayout', handlerName: 'system_table_tools.GetFilterbarSectionLayoutHandler' },
        { routeName: 'saveFilterbarSectionLayout', handlerName: 'system_table_tools.SaveFilterbarSectionLayoutHandler' },
        { routeName: 'updateTabOrder', handlerName: 'system_table_tools.UpdateTabOrderHandler' },
    ]),
    authAndUser: Object.freeze([
        { routeName: 'getViewFieldSets', handlerName: 'system_table_tools.GetViewFieldSetsHandler' },
        { routeName: 'savePersonalDatasetSortDefault', handlerName: 'system_table_tools.SavePersonalDatasetSortDefaultHandler' },
        { routeName: 'deletePersonalDatasetSortDefault', handlerName: 'system_table_tools.DeletePersonalDatasetSortDefaultHandler' },
        { routeName: 'savePersonalViewFieldSet', handlerName: 'system_table_tools.SavePersonalViewFieldSetHandler' },
        { routeName: 'assignPersonalViewFieldSet', handlerName: 'system_table_tools.AssignPersonalViewFieldSetHandler' },
        { routeName: 'resetPersonalViewFieldSet', handlerName: 'system_table_tools.ResetPersonalViewFieldSetHandler' },
        { routeName: 'deletePersonalViewFieldSet', handlerName: 'system_table_tools.DeletePersonalViewFieldSetHandler' },
        { routeName: 'fetchUserProfile', handlerName: 'auth.UserProfileFetchHandler' },
        { routeName: 'updateUserProfile', handlerName: 'auth.UserProfileUpdateHandler' },
        { routeName: 'requestEmailChangeOTP', handlerName: 'auth.RequestEmailChangeOTPHandler' },
        { routeName: 'requestPasswordChangeOTP', handlerName: 'auth.RequestPasswordChangeOTPHandler' },
        { routeName: 'logout', handlerName: 'auth.LogoutHandler' },
        { routeName: 'resetSession', handlerName: 'e_sessions.ResetSessionHandler' },
        { routeName: 'checkFingerprint', handlerName: 'auth.CheckFingerprintHandler' },
    ]),
});

/** @type {Readonly<Record<string, readonly ManifestBackedRouteDescriptor[]>>} */
export const STABLE_CANDIDATE_ROUTE_DESCRIPTORS = Object.freeze(
    Object.fromEntries(
        Object.entries(STABLE_CANDIDATE_ROUTE_SPECS).map(([groupName, routeSpecs]) => [
            groupName,
            Object.freeze(routeSpecs.map((routeSpec) => buildManifestBackedRouteDescriptor(routeSpec))),
        ])
    )
);

/** @type {Readonly<Record<string, readonly StableApiRouteDescriptor[]>>} */
export const TYPED_STABLE_ROUTE_GROUPS = Object.freeze(
    Object.fromEntries(
        Object.entries(TYPED_STABLE_ROUTE_SPECS).map(([groupName, routeSpecs]) => [
            groupName,
            Object.freeze(routeSpecs.map((routeSpec) => buildTypedStableRouteDescriptor(routeSpec))),
        ])
    )
);

/** @type {Readonly<Record<string, readonly string[]>>} */
export const STABLE_CANDIDATE_ROUTE_GROUPS = Object.freeze(
    Object.fromEntries(
        Object.entries(STABLE_CANDIDATE_ROUTE_DESCRIPTORS).map(([groupName, routeDescriptors]) => [
            groupName,
            Object.freeze(routeDescriptors.map((routeDescriptor) => routeDescriptor.routeName)),
        ])
    )
);

/** @type {Readonly<Record<string, readonly string[]>>} */
export const SUPPORTING_ROUTE_GROUPS = Object.freeze({
    browserBootstrap: Object.freeze([
        'productIdentity',
        'fetchCsrfToken',
        'fetchSessionInfo',
        'fetchConfig',
        'login',
        'fetchAboutContent',
    ]),
    translationAndLanguageTools: Object.freeze([
        'translations',
        'publicUiLanguages',
        'adminUiLanguages',
        'getLangKeyTranslations',
        'updateLangKey',
        'devAiTranslateSingle',
    ]),
    exportsAndDiagnostics: Object.freeze([
        'exportTableCsv',
        'importTableCsv',
        'logClientError',
    ]),
    imageSourcePicker: Object.freeze([
        'imageSourcePickerProviders',
        'imageSourcePickerResolve',
        'imageSourcePickerFile',
    ]),
});

/** @type {Readonly<Record<string, readonly string[]>>} */
export const DYNAMIC_ROUTE_GROUPS = Object.freeze({
    frontPageAdministration: Object.freeze([
        'adminFrontPage', 'adminFrontPageBackground', 'adminFrontPageShareImage', 'adminFrontPageArticleButtons',
    ]),
    mediaLibrary: Object.freeze([
        'mediaLibraryList', 'mediaLibraryAttach', 'mediaLibraryDetach',
    ]),
    datasetReads: Object.freeze([
        'fetchContentTables',
        'frontPage',
        'siteArticleButtons',
        'fetchDynamicChildren',
        'fetchComments',
        'createComment',
        'deleteComment',
        'fetchCommentCounts',
        'fetchEmptyRows',
        'fetchTreeData',
        'fetchViewData',
        'datasetPermissions',
        'datasetNames',
        'getResults',
        'getFilterOptions',
        'getIntelligentResults',
        'getResultsVector',
        'getRowCount',
        'getColumns',
        'getOneToMany',
        'getManyToMany',
        'datasetColumns',
        'checkTableRight',
        'checkTableRights',
        'checkTableRightsMulti',
        'getTaskTodoProgress',
        'getDatasetSortDefault',
    ]),
    datasetWritesAndSchema: Object.freeze([
        'fetchForeignKeys',
        'addForeignKey',
        'deleteForeignKey',
        'addRowMultipart',
        'deleteRows',
        'updateRow',
        'createDataset',
        'dropDataset',
        'modifyColumns',
        'updateOids',
        'createTrigger',
        'updateFolder',
        'updateTableFolder',
        'createFolder',
        'deleteFolder',
        'renameTreeNode',
        'generateTranslations',
        'fixTranslations',
        'enableImageAssetLinking',
        'disableImageAssetLinking',
        'removeImageAssetLinking',
        'imageAssetLinkingStatus',
        'assetLinkingStatus',
        'updateImageAssetLinking',
        'enableAttachmentAssetLinking',
        'disableAttachmentAssetLinking',
        'removeAttachmentAssetLinking',
        'attachmentAssetLinkingStatus',
    ]),
    aiAndStreaming: Object.freeze([
        'aiChatCapabilities',
        'aiChatQuery',
        'aiChatCodexQuery',
        'aiChatConversation',
        'rowAIConversation',
        'aiChatSiteAssistantApproval',
        'aiChatAttachment',
        'geocodeAddress',
        'embeddingDatasets',
        'embeddingSourcePolicy',
        'openaiEmbedStream',
        'refreshLangEmbeddings',
        'countLangEmbeddings',
        'getIntelligentResultsStream',
        'textIndexStatus',
        'rebuildSearchVectors',
    ]),
});

export const TYPED_STABLE_ROUTE_NAMES = Object.freeze(
    Object.values(TYPED_STABLE_ROUTE_GROUPS)
        .flat()
        .map((descriptor) => descriptor.routeName)
);

export const STABLE_CANDIDATE_ROUTE_NAMES = Object.freeze(
    Object.values(STABLE_CANDIDATE_ROUTE_GROUPS).flat()
);

export const DYNAMIC_ROUTE_NAMES = Object.freeze(
    Object.values(DYNAMIC_ROUTE_GROUPS).flat()
);

export const SUPPORTING_ROUTE_NAMES = Object.freeze(
    Object.values(SUPPORTING_ROUTE_GROUPS).flat()
);

export const CLASSIFIED_ROUTE_NAMES = Object.freeze(Array.from(new Set([
    ...TYPED_STABLE_ROUTE_NAMES,
    ...STABLE_CANDIDATE_ROUTE_NAMES,
    ...DYNAMIC_ROUTE_NAMES,
    ...SUPPORTING_ROUTE_NAMES,
])));

/**
 * Returns whether a route belongs to the current typed stable allowlist.
 *
 * @param {string} routeName
 * @returns {boolean}
 */
export function isTypedStableRoute(routeName) {
    return TYPED_STABLE_ROUTE_NAMES.includes(routeName);
}

/**
 * Returns the typed stable route descriptor, or null when the route is outside the allowlist.
 *
 * @param {string} routeName
 * @returns {StableApiRouteDescriptor | null}
 */
export function getTypedStableRouteDescriptor(routeName) {
    for (const group of Object.values(TYPED_STABLE_ROUTE_GROUPS)) {
        for (const descriptor of group) {
            if (descriptor.routeName === routeName) {
                return descriptor;
            }
        }
    }

    return null;
}

/**
 * Returns the manifest-backed candidate descriptor, or null when the route is outside the current candidate set.
 *
 * @param {string} routeName
 * @returns {ManifestBackedRouteDescriptor | null}
 */
export function getStableCandidateRouteDescriptor(routeName) {
    for (const group of Object.values(STABLE_CANDIDATE_ROUTE_DESCRIPTORS)) {
        for (const descriptor of group) {
            if (descriptor.routeName === routeName) {
                return descriptor;
            }
        }
    }

    return null;
}

/**
 * @param {{ routeName: string, handlerName: string }} routeSpec
 * @returns {ManifestBackedRouteDescriptor}
 */
function buildManifestBackedRouteDescriptor(routeSpec) {
    const manifestRouteDescriptor = getBackendRouteManifestEntry(routeSpec.handlerName);
    const preferredScenarioDescriptor = getPreferredBackendRouteScenario(manifestRouteDescriptor);

    return Object.freeze({
        routeName: routeSpec.routeName,
        handlerName: routeSpec.handlerName,
        backendPath: manifestRouteDescriptor.path_pattern,
        accessProfile: preferredScenarioDescriptor.profile_name,
        availableScenarios: Object.freeze(
            manifestRouteDescriptor.scenarios.map((scenarioDescriptor) => scenarioDescriptor.name)
        ),
        methods: Object.freeze([...(manifestRouteDescriptor.methods || [])]),
        methodSource: manifestRouteDescriptor.method_source || null,
    });
}

/**
 * @param {{ routeName: string, handlerName: string, requestShape: string, responseShape: string, whyStable: string }} routeSpec
 * @returns {StableApiRouteDescriptor}
 */
function buildTypedStableRouteDescriptor(routeSpec) {
    return Object.freeze({
        ...buildManifestBackedRouteDescriptor(routeSpec),
        requestShape: routeSpec.requestShape,
        responseShape: routeSpec.responseShape,
        whyStable: routeSpec.whyStable,
    });
}
