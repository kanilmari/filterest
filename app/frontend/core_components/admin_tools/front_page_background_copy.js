// Keeps Home's file rejection messages available on existing installations.
export const FRONT_PAGE_BACKGROUND_FEEDBACK_COPY = {
    front_page_background_file_too_large: {
        fi: 'Tiedosto on liian suuri. Valittu koko on {size}, ja enimmäiskoko on alle {limit}. Pienennä tiedostoa tai valitse pienempi tiedosto.',
        en: 'This file is too large. It is {size}, and must be under {limit}. Reduce its size or choose a smaller file.',
        ch: '文件过大。当前大小为 {size}，必须小于 {limit}。请缩小文件或选择较小的文件。',
        yue: '檔案太大。目前大小係 {size}，必須細過 {limit}。請縮細檔案或者揀一個較細嘅檔案。',
        ja: 'ファイルが大きすぎます。選択したファイルは {size} です。{limit} 未満になるよう縮小するか、より小さいファイルを選んでください。',
    },
    front_page_background_file_empty: {
        fi: 'Tiedosto on tyhjä ({size}). Valitse toimiva tiedosto, jonka koko on alle {limit}.',
        en: 'This file is empty ({size}). Choose a working file under {limit}.',
        ch: '文件为空（{size}）。请选择小于 {limit} 的有效文件。',
        yue: '檔案係空嘅（{size}）。請揀一個細過 {limit} 嘅有效檔案。',
        ja: 'ファイルは空です（{size}）。{limit} 未満の有効なファイルを選んでください。',
    },
    front_page_background_file_type: {
        fi: 'Tiedostomuotoa ei tueta. Valittu koko on {size}. Valitse PNG-, JPEG- tai WebP-kuva, jonka koko on alle {imageLimit}, tai MP4- tai WebM-video, jonka koko on alle {videoLimit}.',
        en: 'This file type is unsupported. The selected file is {size}. Choose a PNG, JPEG or WebP image under {imageLimit}, or an MP4 or WebM video under {videoLimit}.',
        ch: '不支持此文件格式。所选文件大小为 {size}。请选择小于 {imageLimit} 的 PNG、JPEG 或 WebP 图片，或小于 {videoLimit} 的 MP4 或 WebM 视频。',
        yue: '唔支援呢種檔案格式。所揀嘅檔案大小係 {size}。請揀細過 {imageLimit} 嘅 PNG、JPEG 或 WebP 圖片，或者細過 {videoLimit} 嘅 MP4 或 WebM 影片。',
        ja: 'このファイル形式には対応していません。選択したファイルは {size} です。{imageLimit} 未満の PNG、JPEG、WebP 画像か、{videoLimit} 未満の MP4、WebM 動画を選んでください。',
    },
};
