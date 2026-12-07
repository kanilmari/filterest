// startup_japanese_copy.go
// Machine-translated Japanese for the language keys the server seeds at startup (#185).
// Between the startup seed catalogues of this package and system_lang_key_translations.
// Exists because these keys are created at startup, after the migration that seeds Japanese for the bootstrap keys.
package startup

import (
	"database/sql"
	"log"

	"github.com/lib/pq"
)

// startupJapaneseCopy is Japanese for every startup seed key that the Japanese
// migration (20261202001850_add_japanese_interface_language.sql) does not cover.
// It is a machine translation the owner accepted for Japanese (J2 and J3,
// 2 December 2026), so each row is written as machine and needs_review.
var startupJapaneseCopy = map[string]string{
	"add_more_views":                           "その他",
	"email_change_confirm":                     "確認してメールアドレスを保存",
	"email_change_heading":                     "新しいメールアドレスの確認",
	"email_change_instruction":                 "新しいメールアドレスに送信された確認コードを入力してください。",
	"enrollment_step":                          "確認方法の設定",
	"fixed_pin_format_error":                   "PINには4～8桁の数字を使用してください。",
	"fixed_pin_mismatch":                       "入力したPINが一致しません。",
	"hide_password":                            "パスワードを非表示",
	"hide_pin":                                 "PINを非表示",
	"login_page_intro_site_html":               "<p><strong>$site_name</strong> へようこそ。この多言語ワークスペースを利用するには、ログインしてください。</p>",
	"login_page_platform_story_easelect_html":  "<p><strong>Easelect</strong> は、多言語対応のデータベースツール兼アプリケーションプラットフォームです。データモデリング、UI、検索、権限、管理を1つのコアに統合し、構造化された情報をばらばらの部品ではなく、本番運用に対応した完全なシステムへと発展させます。</p><h3>1つのコアで、さまざまなシステムを</h3><p>Easelect は、サービスカタログ、チケット管理システム、ドキュメントと添付ファイルのライブラリ、保守記録、登録簿、CRM型のワークスペース、マーケットプレイス型の掲載サービスなどの基盤になります。目指すのは1つの固定されたテンプレートではなく、さまざまな製品へすばやく形を変えられるアプリケーションプラットフォームです。</p><h3>1つのデータセット、複数の表示形式</h3><p>同じデータを、カード、展開したレコードカード、テーブル、転置テーブル、ツリー、チケット表示、データセット設定として開くことができます。表示方法が変わるだけで、別々のツールを行き来する必要はありません。</p><h3>ナビゲーションとフィルターの役割分担</h3><p>ナビゲーションでは、ワークスペース、機能領域、データセットを選択します。フィルターバーでは、現在開いているデータを列ごとに絞り込みます。検索、並べ替え、有効な絞り込み条件は、デスクトップでもモバイルでも通常の操作の一部として常に表示されます。</p><h3>多言語のメニューと多言語のコンテンツ</h3><p>メニュー、操作部品、システムの文言は1つのレイヤーとしてローカライズでき、保存されたコンテンツも項目ごとに多言語化できます。これにより、言語ごとに別々のコピーを管理しなくても、同じアプリケーションでさまざまな利用者に対応できます。</p><h3>AI検索とコンテンツの拡充</h3><p>Easelect は、従来のテキスト検索とベクトルベースのセマンティック検索を組み合わせています。AIは翻訳ワークフローやコンテンツの拡充などのタスクも支援しますが、AIのための後付け機能ではなく、実際に価値を生む場面でこそ活用されます。</p><h3>同じインターフェースでデータモデリングとCRUD</h3><p>テーブル、列、行、リレーション、表示設定は、データを利用するのと同じ環境で管理できます。そのため、このプラットフォームは本番運用にも、新しいアプリケーションを段階的に構築する用途にも適しています。</p><h3>セキュリティは基盤の一部</h3><p>サーバーのルートは、一元化されたアクセス制御とセキュリティのレイヤーを通過します。プラットフォームには、ロール、一元化された認可チェック、CSRFとフィンガープリントの検証、セキュリティヘッダー、レート制限、ファイアウォール機能、IPブロック、メール対応のワークフローがすでに備わっています。</p><h3>今後の展望</h3><p>Easelect の自然な次のステップは、より高度なエージェント型の作業です。独自のデータベースに基づくコンテキストを持つMCP型のアクターが、同じプラットフォーム上で制御された有用な形で動作します。</p>",
	"login_page_platform_story_site_html":      "<p><strong>Filterest</strong> は、構造化されたサイトとワークスペースのための多言語プラットフォームです。コンテンツ、検索、表示形式、権限、管理を1つのインターフェースにまとめています。</p><h3>実現できること</h3><p>Filterest は、公開サービスカタログ、社内のサービス・チケット・ドキュメント用ワークスペース、公開ニュースサイトやイベントサイト、専門分野のリファレンスデータベース、技術ナレッジベースなどとして利用できます。同じ基盤で、誰でも閲覧できる公開、非公開の共同作業、または両者を慎重に管理して組み合わせた形態に対応できます。</p><h3>1つのコンテンツモデル、複数の使い方</h3><p>情報は、カード、テーブル、記事、その他の用途に応じた表示形式で表示できます。検索、フィルター、リレーション、メディア、多言語コンテンツは、別々のツールの寄せ集めにならず、1つのまとまったサイトの一部として機能します。</p><h3>管理された公開</h3><p>一般の読者、社内ユーザー、編集者、管理者は権限によって区別できます。これにより、サイトを小規模な厳選データベースとして始め、のちに管理された共同ワークスペースへと発展させることができます。</p>",
	"login_page_tab_tour":                      "紹介",
	"login_page_tour_gallery_heading":          "画面のスナップショット",
	"login_page_tour_gallery_intro":            "スクリーンショットを開くと、ナビゲーション、カード、テーブル、フィルターが同じUIの中でどのように連携するかを確認できます。",
	"login_page_tour_image_card_view_alt":      "カード表示のスクリーンショット。",
	"login_page_tour_image_card_view_caption":  "カードは、すばやい一覧確認、メディア、レコードの詳細へのすばやい移動を兼ね備えています。",
	"login_page_tour_image_card_view_title":    "カード表示",
	"login_page_tour_image_filterbar_alt":      "フィルターバーのスクリーンショット。",
	"login_page_tour_image_filterbar_caption":  "検索、列ごとのフィルター、並べ替え、有効な絞り込み条件を1か所でまとめて操作できます。",
	"login_page_tour_image_filterbar_title":    "フィルターバー",
	"login_page_tour_image_full_shell_alt":     "アプリケーションのワークスペース全体のスクリーンショット。",
	"login_page_tour_image_full_shell_caption": "カード、ナビゲーション、フィルターを1つのつながったワークスペースで利用できます。",
	"login_page_tour_image_full_shell_title":   "アプリケーションのワークスペース全体",
	"login_page_tour_image_navbar_alt":         "ナビゲーションバーのスクリーンショット。",
	"login_page_tour_image_navbar_caption":     "メインタブ、テーマの切り替え、言語の操作はいつでもすぐに使えます。",
	"login_page_tour_image_navbar_title":       "ナビゲーションとツール",
	"login_page_tour_image_table_view_alt":     "テーブル表示のスクリーンショット。",
	"login_page_tour_image_table_view_caption": "テーブルは、比較、すばやい編集、情報量の多いデータの管理に適しています。",
	"login_page_tour_image_table_view_title":   "テーブル表示",
	"new_password":                             "新しいパスワード",
	"password_change_confirm":                  "確認してパスワードを変更",
	"password_change_heading":                  "パスワード変更の確認",
	"password_change_instruction":              "現在のメールアドレスに送信された確認コードを入力してください。",
	"password_reset_code_sent":                 "アカウントが存在する場合は、確認コードを送信しました。コードと新しいパスワードを入力してください。",
	"password_updated_sign_in":                 "パスワードを更新しました。新しいパスワードでログインしてください。",
	"pin_confirm_hint":                         "選んだPINをもう一度入力してください。",
	"pin_setup_confirm_label":                  "PINの確認",
	"pin_setup_heading":                        "PINを設定",
	"pin_setup_hint":                           "4～8桁の数字です。下に同じPINをもう一度入力して確認してください。",
	"pin_setup_instruction":                    "ログイン時に使用する4～8桁のPINを決めてください。",
	"pin_setup_label":                          "PIN",
	"reset_code_empty":                         "復旧コードを入力してください。",
	"reset_code_error":                         "復旧コードが正しくないか、有効期限が切れています。コードを確認するか、新しいコードをリクエストしてください。",
	"reset_code_hint":                          "英数字9文字です。下に新しいパスワードを入力してください。",
	"reset_code_label":                         "復旧コード",
	"reset_heading":                            "パスワードのリセット",
	"reset_password":                           "パスワードをリセット",
	"reset_password_empty":                     "新しいパスワードを入力してください。",
	"reset_password_hint":                      "アカウントの新しいパスワードを設定してください。",
	"reset_step":                               "アカウントの復旧",
	"send_code":                                "コードを送信",
	"show_password":                            "パスワードを表示",
	"show_pin":                                 "PINを表示",
	"system_app_db_compatibility":              "アプリとデータベースの互換性",
	"totp_setup_heading":                       "認証アプリの確認",
	"totp_setup_instruction":                   "認証アプリにアカウントを追加したら、表示されている現在の確認コードを入力してください。",
	"verification_attempts":                    "残りの試行回数：$count。",
	"verification_back":                        "ログインに戻る",
	"verification_checking":                    "確認中…",
	"verification_code_empty":                  "確認コードを入力してください。",
	"verification_code_label":                  "確認コード",
	"verification_email_error":                 "確認コードが正しくないか、有効期限が切れています。コードを確認するか、新しいコードをリクエストしてください。",
	"verification_email_format":                "コードの英数字9文字をすべて入力してください。",
	"verification_email_hint":                  "英数字9文字です。スペースを含むコード全体をそのまま貼り付けることもできます。",
	"verification_email_instruction":           "メールで送信された確認コードを入力してください。",
	"verification_expired":                     "この確認は終了しました。もう一度確認を開始してください。",
	"verification_heading":                     "ログインの確認",
	"verification_locked":                      "試行回数が多すぎます。しばらく待ってから、もう一度お試しください。",
	"verification_pin_empty":                   "PINを入力してください。",
	"verification_pin_error":                   "PINが正しくありません。確認して、もう一度お試しください。",
	"verification_pin_format":                  "PINには4～8桁の数字を使用してください。",
	"verification_pin_help":                    "PINを忘れた場合は、サイト管理者に連絡してください。",
	"verification_pin_help_action":             "PINでお困りですか？",
	"verification_pin_hint":                    "4～8桁の数字です。ログインのたびに同じPINを使用してください。",
	"verification_pin_instruction":             "ログイン用に設定したPINを入力してください。",
	"verification_pin_label":                   "PIN",
	"verification_recipient":                   "送信先",
	"verification_resend":                      "新しいコードをリクエスト",
	"verification_resending":                   "新しいコードをリクエスト中…",
	"verification_send_failed":                 "コードを送信できませんでした。もう一度お試しください。",
	"verification_sign_in":                     "確認してログイン",
	"verification_step":                        "ログイン · ステップ 2/2",
	"verification_totp_error":                  "確認コードが正しくありません。アプリに表示されている現在のコードを入力してください。",
	"verification_totp_format":                 "6桁の数字を入力してください。",
	"verification_totp_help":                   "認証アプリを使用できない場合は、サイト管理者に連絡してください。",
	"verification_totp_help_action":            "認証アプリを使用できませんか？",
	"verification_totp_hint":                   "6桁の数字です。アプリに現在表示されているコードを使用してください。",
	"verification_totp_instruction":            "認証アプリに表示されている現在の確認コードを入力してください。",
	"verification_unavailable":                 "確認は一時的に利用できません。しばらくしてから、もう一度お試しください。",
	"view_calendar":                            "カレンダー",
	"view_card":                                "カード",
	"view_cloud_management":                    "クラウド管理",
	"view_map":                                 "地図",
	"view_normal":                              "リスト",
	"view_product_card":                        "商品カード",
	"view_settings":                            "設定",
	"view_table":                               "テーブル",
	"view_ticket":                              "チケット",
	"view_transposed":                          "比較",
	"view_tree":                                "ツリー",
}

// startupSeedCatalogues are the catalogues whose English the Japanese copy was translated from.
func startupSeedCatalogues() [][]startupLangKeySeed {
	return [][]startupLangKeySeed{
		appDBCompatibilityLangKeySeeds, loginPageLangKeySeeds, loginSecondStepLangKeySeeds,
		verificationSetupLangKeySeeds, viewSelectorLangKeySeeds, articleRecordBarLangKeySeeds,
	}
}

const startupJapaneseCopyQuery = `
	INSERT INTO system_lang_key_translations (lang_key_id, language_code, translation, source_kind, review_status)
	SELECT keys.id, 'ja', copy.japanese, 'machine', 'needs_review'
	FROM unnest($1::text[], $2::text[], $3::text[]) AS copy(lang_key, japanese, english)
	JOIN system_lang_keys AS keys
	  ON keys.lang_key = copy.lang_key
	 AND btrim(keys.en) = btrim(copy.english)
	JOIN system_languages AS language ON language.language_code = 'ja'
	ON CONFLICT (lang_key_id, language_code) DO NOTHING
`

// EnsureStartupJapaneseCopy writes the Japanese of the startup seed keys once the
// keys exist, under the rules of the Japanese migration: only where the site has
// the language registered, only where the site's English still equals the English
// the text was translated from, and never over a Japanese text the site already has.
func EnsureStartupJapaneseCopy(db *sql.DB) {
	var keys, japanese, english []string
	seen := make(map[string]bool, len(startupJapaneseCopy))
	for _, seeds := range startupSeedCatalogues() {
		for _, seed := range seeds {
			text, translated := startupJapaneseCopy[seed.langKey]
			if !translated || seen[seed.langKey] {
				continue
			}
			seen[seed.langKey] = true
			keys, japanese, english = append(keys, seed.langKey), append(japanese, text), append(english, seed.en)
		}
	}
	if _, err := db.Exec(startupJapaneseCopyQuery, pq.Array(keys), pq.Array(japanese), pq.Array(english)); err != nil {
		log.Printf("[STARTUP] Error writing Japanese startup copy: %v", err)
	}
}
