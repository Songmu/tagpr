# Changelog と GitHub Releases

tagpr はリリースノートの生成を GitHub に委任します。独自のプルリクエスト分類ルールを実装するのではなく、[Generate release notes API][github-generate-release-notes-api] を使います。

これにより、Git の生の履歴をコピーするより有用な出発点が得られます。プルリクエストのタイトルはユーザーに見える変更を説明し、ラベルでグループ化でき、メンテナーはリリース前に結果をレビューできます。tagpr は生成された Markdown を [Keep a Changelog][keep-a-changelog] 形式の changelog エントリに変換します。

## 生成フロー

tagpr はリリースプルリクエストの準備時に生成ノートが必要な場合、次の情報を GitHub に渡します。

- 提案された次のタグ。
- 存在する場合は前回のリリースタグ。
- 設定されたリリースブランチ。
- リリースノート設定のパス。

GitHub は 2 つのバージョン間にあるプルリクエストとコントリビューターの生成リリースノートを返します。tagpr はそのノートを changelog エントリに変換し、テンプレートが `.Changelog` を参照する位置に生成ノートを含めます。

リリースプルリクエストのマージ後、GitHub Release の作成が有効な場合、tagpr は最終タグ用にノートを再生成し、返されたタイトルと本文を Release に使います。リリース作成前にノートを生成することで、リリースプルリクエスト自身がリリース済みの変更として含まれることも防ぎます。

## 独自のノートを追加する {#add-your-own-notes}

生成ノートは変更の一覧であり、ユーザーが何をすべきかは伝えません。アップグレード時の注意などの独自の文章を追加するには、リリース PR ブランチの changelog を編集し、新しいバージョンのセクションで次のマーカーの間に書きます。

```markdown
## [v1.3.0](https://github.com/...) - 2026-01-02

<!-- tagpr:notes -->
### Upgrade notes

- The `--old` option has been removed. Use `--new` instead.
<!-- /tagpr:notes -->

- Add the new option by @someone in https://github.com/...
```

tagpr はリリースプルリクエストの更新時にこのノートを引き継ぎ、本文にも表示します。マージ後は、マージされたコミットからノートを読み取り、GitHub Release の生成ノートの前に置きます。新しいバージョンのセクションに対するその他の編集は、更新のたびに tagpr がセクションを再生成するため保持されません。`tagpr.changelog = false` の場合、ノートは利用できません。

## 生成ノートをカスタマイズする {#customize-generated-notes}

GitHub はデフォルトで `.github/release.yml` または `.github/release.yaml` を読み取ります。このファイルでは次を定義できます。

- changelog のカテゴリと、プルリクエストをそこへ分類するラベル。
- リリースノートから除外するラベルと作成者。
- 分類されない変更に使うラベル。

完全なスキーマは GitHub の[自動生成リリースノートのドキュメント][github-generated-release-notes]を参照してください。

どちらのデフォルトファイルも存在しない場合、tagpr は初回実行時に次の最小設定を作成します。

```yaml
changelog:
  exclude:
    labels:
      - tagpr
```

この除外により、tagpr 自身のリリースプルリクエストが生成された変更一覧から除外されます。

## 別の設定パスを使う

monorepo の各プロジェクトに独自のリリースノートルールが必要な場合は、`tagpr.releaseYAMLPath` を設定します。

```ini
# tools/.tagpr
[tagpr]
    tagPrefix = tools
    changelogFile = tools/CHANGELOG.md
    releaseYAMLPath = .github/tools-release.yml
```

パスは `.tagpr` ファイルからではなく、リポジトリルートからの相対パスです。設定したファイルがリリースブランチに存在しない場合は、`tagpr.releaseYAMLPath` を設定する前に作成してコミットしてください。デフォルトの `.github/release.yml` とは異なり、カスタム設定パスが存在しない場合、リリースプルリクエストから自動的に用意することはできません。

### モノレポでのヒント: モジュールごとにノートを絞り込む {#monorepo-tip-filter-notes-by-module}

生成されたリリースプルリクエストだけでなく、各モジュールの変更を含むプルリクエストにラベルを付与します。たとえば、次のように設定した `actions/labeler` をプルリクエスト用ワークフローから実行すると、ラベル付与を自動化できます。

```yaml
# .github/labeler.yml
tools:
  - changed-files:
      - any-glob-to-any-file:
          - "tools/**"
          - ".github/tools-release.yml"
```

続いて、前述の `.tagpr` の例で指定した `.github/tools-release.yml` に、そのラベルが付いたプルリクエストだけを含めるルールを設定します。

```yaml
changelog:
  exclude:
    labels:
      - tagpr
  categories:
    - title: Changes
      labels:
        - tools
```

すべてのプルリクエストを拾う `*` のカテゴリを設けなければ、モジュールのラベルに一致しないプルリクエストは掲載されません。`tagpr` ラベルを除外することで、モジュールのラベルも付いたリリースプルリクエストが掲載されるのを防ぎます。

絞り込みはファイル単位ではなくプルリクエスト単位です。複数のモジュールを変更するプルリクエストは、それぞれのモジュールのノートに掲載される場合があります。既存のプルリクエストを含めるには、対応するラベルを付与する必要があります。ルートのリリースノート設定は、リポジトリ全体を対象にしたままでも構いません。モジュールの tagpr ワークフローにパスフィルタを使う場合は、リリースノート設定のパスも含めると、そのルールの変更時にもワークフローを実行できます。

## 制御ファイルとリリース作成

生成されたノートはいくつかの場所で使われますが、次の設定で tagpr が書き込む成果物を制御します。

- `tagpr.changelog = false` は changelog ファイルの作成または更新を停止する。
- `tagpr.changelogFile` はデフォルトの `CHANGELOG.md` から changelog のパスを変更する。
- `tagpr.release = true` は公開済み GitHub Release を作成する。
- `tagpr.release = draft` は draft の GitHub Release を作成する。
- `tagpr.release = false` は GitHub Release を作成せずにタグを作成する。

リリースノートは、結果が必要な場合だけ生成されます。

| フェーズ | 生成する条件 |
| --- | --- |
| リリースプルリクエストの準備時 | `tagpr.changelog` が有効、または有効なプルリクエストテンプレートの描画時に `.Changelog` が評価される |
| マージ後 | `tagpr.release` が `true` または `draft` |

したがって、`tagpr.changelog = false` を設定し、`.Changelog` を含まないプルリクエストテンプレートを使うと、プルリクエストの準備時に Generate Release Notes API を呼びません。`.Changelog` は遅延評価されるため、使われないテンプレート定義や実行されない条件分岐内の参照でも API を呼びません。さらに `tagpr.release = false` を設定すると、マージ後もこの API を呼びません。設定したテンプレートの解析または描画に失敗した場合は、`.Changelog` を参照する組み込みテンプレートにフォールバックするため、従来どおりノートを生成します。

タグ付け後にリリースアセットをビルドする必要がある場合は、immutable release を有効にする前に [Immutable Releases の活用と連携](immutable-releases.md) を参照してください。tagpr に draft の準備を任せるタイミングと、別のワークフローにリリース作成を委任するタイミングを説明しています。

[github-generated-release-notes]: https://docs.github.com/en/repositories/releasing-projects-on-github/automatically-generated-release-notes
[github-generate-release-notes-api]: https://docs.github.com/en/rest/releases/releases#generate-release-notes-content-for-a-release
[keep-a-changelog]: https://keepachangelog.com/
