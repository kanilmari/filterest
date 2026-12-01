// admin_version_info_panel_view.js
// Renders and positions the administrator version-information disclosure panel.
// Bridges localized version rows and refresh actions with one semantic table view.
// Exists to keep DOM and viewport mechanics separate from release-fetch state.

const VERSION_INFO_PANEL_GAP_PX = 8;
const VERSION_INFO_PANEL_VIEWPORT_MARGIN_PX = 12;

export function renderAdminVersionInfoRows(panel, rows, title) {
    const heading = document.createElement("thead");
    const headingRow = document.createElement("tr");
    const headingCell = document.createElement("th");
    headingCell.colSpan = 2;
    headingCell.classList.add("filterbar-clock-bar__version-info-title");
    headingCell.textContent = title;
    headingRow.appendChild(headingCell);
    heading.appendChild(headingRow);

    const bodies = [];
    for (const { id, label, value, href = "", group = "", marked = false } of rows) {
        if (!bodies.length || bodies.at(-1).dataset.versionInfoGroup !== group) {
            const body = document.createElement("tbody");
            body.classList.add("filterbar-clock-bar__version-info-group");
            body.dataset.versionInfoGroup = group;
            bodies.push(body);
        }
        const row = document.createElement("tr");
        const keyCell = document.createElement("th");
        keyCell.scope = "row";
        keyCell.classList.add("filterbar-clock-bar__version-info-key");
        keyCell.dataset.versionInfoKey = id;
        keyCell.textContent = label;

        const valueCell = document.createElement("td");
        valueCell.classList.add("filterbar-clock-bar__version-info-value");
        valueCell.dataset.versionInfoValue = id;
        if (marked) {
            const mark = document.createElement("span");
            mark.classList.add("filterbar-clock-bar__version-info-mark");
            mark.dataset.testid = `filterbar-admin-version-info-mark-${id}`;
            mark.setAttribute("aria-hidden", "true");
            valueCell.appendChild(mark);
        }
        if (href) {
            const releaseLink = document.createElement("a");
            releaseLink.classList.add("filterbar-clock-bar__version-info-link");
            releaseLink.dataset.testid = `filterbar-admin-version-info-link-${id}`;
            releaseLink.href = href;
            releaseLink.target = "_blank";
            releaseLink.rel = "noopener noreferrer";
            releaseLink.textContent = value;
            valueCell.appendChild(releaseLink);
        } else {
            valueCell.append(value);
        }

        row.append(keyCell, valueCell);
        bodies.at(-1).appendChild(row);
    }
    panel.replaceChildren(heading, ...bodies);
}

export function renderAdminVersionInfoMessage(panel, title, message) {
    const heading = document.createElement("thead");
    const headingRow = document.createElement("tr");
    const headingCell = document.createElement("th");
    headingCell.colSpan = 2;
    headingCell.classList.add("filterbar-clock-bar__version-info-title");
    headingCell.textContent = title;
    headingRow.appendChild(headingCell);
    heading.appendChild(headingRow);

    const body = document.createElement("tbody");
    const messageRow = document.createElement("tr");
    const messageCell = document.createElement("td");
    messageCell.colSpan = 2;
    messageCell.classList.add("filterbar-clock-bar__version-info-message");
    messageCell.textContent = message;
    messageRow.appendChild(messageCell);
    body.appendChild(messageRow);
    panel.replaceChildren(heading, body);
}

/** Keeps the refresh action present, exposing server cooldown evidence beside the control. */
export function appendAdminVersionRefreshControl(
    panel,
    labels,
    { checking = false, cooldownUntil = "", onCheckAgain = () => {} } = {},
) {
    const body = panel.tBodies[panel.tBodies.length - 1];
    if (!body) return;

    const row = document.createElement("tr");
    row.classList.add("filterbar-clock-bar__version-refresh-row");
    const cell = document.createElement("td");
    cell.colSpan = 2;
    const button = document.createElement("button");
    button.type = "button";
    button.classList.add("filterbar-clock-bar__version-refresh-button");
    button.dataset.testid = "filterbar-admin-version-check-again";
    button.disabled = checking || Boolean(cooldownUntil);
    button.textContent = labels.checkAgain;
    button.addEventListener("click", onCheckAgain);
    cell.appendChild(button);

    if (checking || cooldownUntil) {
        const message = document.createElement("span");
        message.id = `${panel.id}-refresh-status`;
        message.classList.add("filterbar-clock-bar__version-refresh-status");
        message.setAttribute("role", "status");
        message.textContent = cooldownUntil ? `${labels.refreshAllowed} ${cooldownUntil}`
            : labels.checkingAgain;
        button.title = message.textContent;
        button.setAttribute("aria-describedby", message.id);
        cell.appendChild(message);
    }

    row.appendChild(cell);
    body.appendChild(row);

    const guidanceRow = document.createElement("tr");
    const guidance = document.createElement("td");
    guidance.colSpan = 2;
    guidance.classList.add("filterbar-clock-bar__version-operator-guidance");
    guidance.textContent = labels.siteOperator;
    guidanceRow.appendChild(guidance);
    body.appendChild(guidanceRow);
}

function clampPanelCoordinate(value, minimum, maximum) {
    return Math.min(Math.max(value, minimum), Math.max(minimum, maximum));
}

export function positionAdminVersionInfoPanel(indicator, panel) {
    if (panel.hidden || panel.parentElement !== document.body) return;

    const anchorRect = indicator.getBoundingClientRect();
    const panelRect = panel.getBoundingClientRect();
    const viewportWidth = window.innerWidth || document.documentElement.clientWidth;
    const viewportHeight = window.innerHeight || document.documentElement.clientHeight;
    const maximumLeft = viewportWidth
        - VERSION_INFO_PANEL_VIEWPORT_MARGIN_PX
        - panelRect.width;
    const left = clampPanelCoordinate(
        anchorRect.right - panelRect.width,
        VERSION_INFO_PANEL_VIEWPORT_MARGIN_PX,
        maximumLeft,
    );
    const topWhenAbove = anchorRect.top - VERSION_INFO_PANEL_GAP_PX - panelRect.height;
    const topWhenBelow = anchorRect.bottom + VERSION_INFO_PANEL_GAP_PX;
    const spaceAbove = anchorRect.top - VERSION_INFO_PANEL_VIEWPORT_MARGIN_PX;
    const spaceBelow = viewportHeight
        - anchorRect.bottom
        - VERSION_INFO_PANEL_VIEWPORT_MARGIN_PX;
    const placeAbove = topWhenAbove >= VERSION_INFO_PANEL_VIEWPORT_MARGIN_PX
        || spaceAbove >= spaceBelow;
    const maximumTop = viewportHeight
        - VERSION_INFO_PANEL_VIEWPORT_MARGIN_PX
        - panelRect.height;
    const top = clampPanelCoordinate(
        placeAbove ? topWhenAbove : topWhenBelow,
        VERSION_INFO_PANEL_VIEWPORT_MARGIN_PX,
        maximumTop,
    );

    panel.style.left = `${Math.round(left)}px`;
    panel.style.top = `${Math.round(top)}px`;
    panel.dataset.versionInfoPlacement = placeAbove ? "top" : "bottom";
}
