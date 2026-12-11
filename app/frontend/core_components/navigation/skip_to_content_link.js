// skip_to_content_link.js
// Moves keyboard focus past the menu to the page's main content.
// Between the page's first link (index.html) and the content region (#tabs_container), or the
// article index's readable list (#server-article) while the application is not on screen.
// Exists so a keyboard reader need not tab through every menu control on each page.

const link = document.getElementById('skipToContentLink');

const isShown = (element) => Boolean(element?.getClientRects().length);

link?.addEventListener('click', (event) => {
    // The address keeps its own hash (an image-first picture, for one): focus moves, the URL does not.
    event.preventDefault();
    // Until the application is on screen its content region is hidden. The article
    // index's link leads to the server's list then (its own target, K66).
    const region = document.getElementById('tabs_container');
    const content = isShown(region) ? region : document.querySelector(link.getAttribute('href'));
    if (!isShown(content)) return;
    if (!content.hasAttribute('tabindex')) content.setAttribute('tabindex', '-1');
    content.focus({ preventScroll: true });
    content.scrollIntoView({ block: 'start' });
});
