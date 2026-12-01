// dataset_search_permission_reader.js
// Reads the existing AI route permission for the AI stage of a dataset search.
// Connects the AI group, its location control and its count with the route-right cache.
// Keeps paid search separate from the readable catalogue, text listing and other datasets' matches.
import { isMaintenanceBrowsing } from "../../maintenance_browsing.js";
import { hasCachedRouteRights } from "../../permission_cache_reader.js";

export function hasDatasetAiSearchPermission() {
    return !isMaintenanceBrowsing() && hasCachedRouteRights("/api/get-intelligent-results");
}
