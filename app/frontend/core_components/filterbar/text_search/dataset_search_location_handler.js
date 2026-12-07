// dataset_search_location_handler.js
// Handles dataset-search geolocation helpers and location-row visibility toggles.
// Bridges browser geolocation and the tab's session storage with registered dataset-search components.
// Exists to keep location concerns separate from search rendering and streaming logic.
import { datasetSearchRegistry } from "./dataset_search_state_reader.js";
import { parseGpsCoordString } from "./dataset_search_location_handler_helpers.js";
import { readTabSessionValue } from '../../state_stores/tab_session_storage.js';

export function showLocationRow(tableName) {
    const components = datasetSearchRegistry.get(tableName);
    if (!components) return;
    components.forEach((component) => component.setLocationRowVisible(true));
}

export async function requestGpsPosition() {
    return new Promise((resolve, reject) => {
        if (!navigator.geolocation)
            return reject(new Error("Geolocation API puuttuu"));
        navigator.geolocation.getCurrentPosition(
            (pos) =>
                resolve({
                    lat: pos.coords.latitude,
                    lon: pos.coords.longitude,
                    accuracy: pos.coords.accuracy,
                }),
            (err) => reject(err),
            { enableHighAccuracy: true, maximumAge: 60_000, timeout: 10_000 }
        );
    });
}

export function getStoredGpsCoords(storageKey) {
    // K114: coordinates are kept only while the tab is open (browser_data_policy.js).
    const raw = readTabSessionValue(storageKey);
    return parseGpsCoordString(raw);
}
