"""Fresh-install and upgrade contract for the sign-in page's privacy notice link.

Owner decision K111 (7.12.2026): signing in does not require accepting the
privacy notice, so the page shows a plain "Read the privacy notice" link instead
of a required checkbox. The server never stored the tick.
"""

import re
from pathlib import Path


REPO_ROOT = Path(__file__).resolve().parents[2]
PUBLIC_SOURCE_ROOT = (
    REPO_ROOT / "filterest"
    if (REPO_ROOT / "filterest/go.mod").is_file()
    else REPO_ROOT
)
LOGIN_TEMPLATE = PUBLIC_SOURCE_ROOT / "frontend" / "templates" / "login.html"
AUTH_DIR = PUBLIC_SOURCE_ROOT / "frontend" / "core_components" / "auth"
PRIVATE_GENERATOR_LANG_SEED = (
    PUBLIC_SOURCE_ROOT
    / "server_tools/public_bootstrap/source/app_tables.lang_keys.sql"
)
GENERATED_PUBLIC_LANG_SEED = (
    PUBLIC_SOURCE_ROOT / "server_tools/public_bootstrap/seed_data.sql"
)
PUBLIC_LANG_SEED = (
    PRIVATE_GENERATOR_LANG_SEED
    if PRIVATE_GENERATOR_LANG_SEED.is_file()
    else GENERATED_PUBLIC_LANG_SEED
)
MIGRATIONS = REPO_ROOT / "server_tools" / "migrations"
FULL_SENTENCE_MIGRATION = MIGRATIONS / "20260817000003_simplify_login_privacy_acceptance.sql"
LINK_MIGRATION = MIGRATIONS / "20261207011100_replace_login_privacy_acceptance_with_link.sql"
RETIRED_ACCEPTANCE_KEYS = (
    "privacy_notice_login_acceptance",
    "privacy_notice_login_acceptance_prefix",
    "privacy_notice_login_acceptance_link",
    "privacy_notice_login_acceptance_suffix",
)


def _privacy_block(template: str) -> str:
    return template.split('<div class="privacy-notice-link">', 1)[1].split("</div>", 1)[0]


def test_login_shows_a_plain_link_and_no_required_acceptance():
    template = LOGIN_TEMPLATE.read_text(encoding="utf-8")
    privacy_block = _privacy_block(template)

    assert privacy_block.count("<a ") == 1
    assert (
        '<a href="#" id="privacy-notice-link" data-lang-key="privacy_notice_login_read_link" '
        'data-testid="login-privacy-notice-link">Read the privacy notice</a>'
    ) in privacy_block
    assert "<input" not in privacy_block
    assert "<label" not in privacy_block
    assert "privacy-accept" not in template
    assert "privacy_notice_login_acceptance" not in template


def test_login_scripts_no_longer_require_the_acceptance_checkbox():
    for name in ("login_page_builder.js", "login_modal_printer.js"):
        source = (AUTH_DIR / name).read_text(encoding="utf-8")
        assert "privacy-accept" not in source, name
        assert "privacyCheckbox" not in source, name
        # The link still opens the privacy notice.
        assert "#privacy-notice-link" in source or '"privacy-notice-link"' in source, name


def test_standalone_login_has_main_landmark_and_visible_link_affordances():
    template = LOGIN_TEMPLATE.read_text(encoding="utf-8")
    auth_css = (AUTH_DIR / "auth.css").read_text(encoding="utf-8")

    main = re.search(r"<main\b[^>]*>", template)
    assert main and 'class="auth-page-shell"' in main.group(0) and 'data-testid="login-page-shell"' in main.group(0)
    assert "</main>\n    {{end}}" in template
    assert ".privacy-notice-link a {" in auth_css
    assert ".auth-secondary-actions a {" in auth_css
    assert auth_css.count("text-decoration: underline;") >= 3
    assert "color: var(--auth-link-color" in auth_css
    # The checkbox layout went with the checkbox.
    assert '.privacy-notice-link input[type="checkbox"]' not in auth_css
    assert ".privacy-notice-copy" not in auth_css


def test_new_and_upgraded_installations_ship_the_link_in_every_language():
    migration = LINK_MIGRATION.read_text(encoding="utf-8")
    public_seed = PUBLIC_LANG_SEED.read_text(encoding="utf-8")

    assert "privacy_notice_login_read_link" in public_seed
    # New installations no longer seed the acceptance keys. Existing databases keep
    # them: automatic language-key retirement is paused, so no migration deletes keys.
    for retired in RETIRED_ACCEPTANCE_KEYS:
        assert f"'{retired}'" not in public_seed, retired
    assert "DELETE" not in migration.upper()
    assert "INSERT INTO public.system_lang_key_translations" in migration
    for language_code, text, status in (
        ("fi", "Lue tietosuojaseloste", "approved"),
        ("en", "Read the privacy notice", "approved"),
        ("zh-CN", "阅读隐私声明", "needs_review"),
        ("zh-TW", "閱讀隱私權聲明", "needs_review"),
        ("zh-HK", "閱讀私隱聲明", "needs_review"),
    ):
        assert f"('privacy_notice_login_read_link', '{language_code}', '{text}', '{status}')" in migration


def test_original_9_0_0_migration_is_preserved_as_immutable_history():
    migration = FULL_SENTENCE_MIGRATION.read_text(encoding="utf-8")

    assert "privacy_notice_login_acceptance" in migration
    assert "To sign in, you must accept the privacy notice." in migration


def test_public_fallback_titles_do_not_expose_front_page_wording():
    public_seed = PUBLIC_LANG_SEED.read_text(encoding="utf-8")
    derived_titles = public_seed.split(
        "SELECT tables.table_name || '_front_page' AS lang_key", 1
    )[1]

    assert "base.en || ' front page'" not in derived_titles
    assert "base.fi || ' – etusivu'" not in derived_titles
