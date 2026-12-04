// skip_to_content_link.js
// Moves keyboard focus past the menu to the page's main content.
// Between the page's first link (index.html) and the content region (#tabs_container).
// Exists so a keyboard reader need not tab through every menu control on each page.

const link = document.getElementById('skipToContentLink');

link?.addEventListener('click', (event) => {
    // The address keeps its own hash (an image-first picture, for one): focus moves, the URL does not.
    event.preventDefault();
    const content = document.getElementById('tabs_container');
    if (!content) return;
    content.focus({ preventScroll: true });
    content.scrollIntoView({ block: 'start' });
});
