// card_heading_icon_palette_control.js
// Connect the symbol checkbox to the effective heading layout and editing rights.
// Keep the stored choice visible when the layout prevents it from taking effect.
// Attach both explanations across language and scope changes.
export function buildCardHeadingIconControl(scopeName, onChange) {
    const element = document.createElement('div');
    element.className = 'dataset-cover-test-palette__select';
    const label = document.createElement('label');
    label.className = 'dataset-cover-test-palette__toggle';
    const input = document.createElement('input');
    input.type = 'checkbox';
    input.dataset.testid = 'dataset-cover-test-palette-card-heading-icon';
    const text = document.createElement('span');
    const hint = document.createElement('small');
    const note = document.createElement('small');
    hint.id = `${input.dataset.testid}-${scopeName}`;
    note.id = `${hint.id}-multi`;
    label.append(input, text);
    element.append(label, hint, note);
    input.addEventListener('change', () => onChange(input.checked));
    return {
        element,
        setValue(value) { input.checked = value; },
        setState({ layout, editable }) {
            const locked = layout === 'beside_image_multi_line';
            input.disabled = locked || !editable;
            input.setAttribute('aria-disabled', String(input.disabled));
            element.classList.toggle('is-locked', locked);
            note.hidden = !locked;
            input.setAttribute('aria-describedby', note.hidden ? hint.id : `${hint.id} ${note.id}`);
        },
        setCopy(copy) {
            text.textContent = copy.cardHeadingIcon;
            hint.textContent = copy.cardHeadingIconHint;
            note.textContent = copy.cardHeadingIconMultiNote;
        },
    };
}
