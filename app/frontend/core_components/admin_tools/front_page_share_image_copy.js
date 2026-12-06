// front_page_share_image_copy.js
// Supplies the share image section's copy before database translations arrive (K68).
// Registered by the shared fallback catalogue; components still request language keys.
// Finnish and English are authored here; other languages wait for translation review.

export const FRONT_PAGE_SHARE_IMAGE_TRANSLATION_FALLBACKS = Object.freeze({
    front_page_share_image: { fi: 'Jakokuva', en: 'Share image' },
    front_page_share_image_help: {
        fi: 'Kuva, joka näkyy, kun sivuston etusivun tai osion linkki jaetaan somessa. PNG tai JPEG, vähintään 600 × 315 pikseliä ja alle 10 Mt; suositus 1200 × 630. Kuva rajataan keskeltä kokoon 1200 × 630, ja esikatselu näyttää rajauksen. Ilman jakokuvaa jaossa näkyy sivustokuvake.',
        en: 'The picture shown when a link to the site\'s Home or a section is shared on social media. PNG or JPEG, at least 600 × 315 pixels and under 10 MB; 1200 × 630 is recommended. It is cropped around its centre to 1200 × 630, and the preview shows the crop. Without a share image, shares show the site icon.',
    },
    front_page_upload_share_image: { fi: 'Valitse jakokuvatiedosto', en: 'Choose a share image file' },
    front_page_remove_share_image: { fi: 'Poista jakokuva', en: 'Remove share image' },
    front_page_share_image_invalid: {
        fi: 'Valitse PNG- tai JPEG-kuva, joka on vähintään 600 × 315 pikseliä ja alle 10 Mt.',
        en: 'Choose a PNG or JPEG image of at least 600 × 315 pixels and under 10 MB.',
    },
    front_page_share_image_error: {
        fi: 'Tallennettu jakokuva-asetus on virheellinen. Vaihda kuva tai poista se.',
        en: 'The saved share image setting is invalid. Replace or remove it.',
    },
    front_page_share_image_save_failed: {
        fi: 'Jakokuvaa ei voitu tallentaa. Tarkista kuva ja yritä uudelleen.',
        en: 'The share image could not be saved. Check the image and try again.',
    },
});
