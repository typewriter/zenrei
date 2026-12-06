Zenrei is a service that can search the use history of class name, method name, and variable name from GitHub's most starred repositories.

GitHubのスター数上位のリポジトリから，クラス名・メソッド名・変数名の使用実績を検索できるサービスです．

## Usage

### Web

Available at [https://zenrei.nyamikan.net/](https://zenrei.nyamikan.net/)

### API

#### /v1/search

Returns use places of the specified name.

```
$ curl https://zenrei.nyamikan.net/v1/search?q=test_method
{
  "test_method": [
    {
      "Repository": "oracle/truffleruby",
      "Filename": "tool/parse_mri_errors.rb",
      "Type": 31,
      "Name": "test_method"
    },
    {
      "Repository": "ruby/ruby",
      "Filename": "sample/simple-bench.rb",
      "Type": 30,
      "Name": "test_methods"
    }
  ]
}
```

Parameter | Type | Description
--|--|--
q|string|name (case sensitive, forward match)

Key | Type | Description
--|--|--
Repository | String | repository name
Filename | String | file path in repository
Type | Number | name type<br>10: class<br>11: module<br>20: method<br>30: variable<br>31: parameter<br>32: instance variable<br>33: global variable<br>34: class variable
Name | String | class/method/variable name

#### /v1/suggest

Returns the usage frequencies of the specified name.

```
$ curl https://zenrei.nyamikan.net/v1/suggest?q=ssl_context
[
  {
    "Name": "ssl_context",
    "Type": 0,
    "Count": 42
  },
  {
    "Name": "ssl_context_without_verify",
    "Type": 0,
    "Count": 2
  },
  {
    "Name": "ssl_context_with_verify",
    "Type": 0,
    "Count": 2
  }
]
```

Parameter | Type | Description
--|--|--
q|string|name (case insensitive, forward match)

Key | Type | Description
--|--|--
Name | String | class/method/variable name
Type | Number | name type (unused)
Count | Number | number of use

#### /v1/synonym

Returns the synonyms of the specified name.

```
$ curl https://zenrei.nyamikan.net/v1/synonym?q=estimated
[
  {
    "Synset": "05803379-n",
    "Lang": "eng",
    "Name": "estimation"
  },
  {
    "Synset": "05803379-n",
    "Lang": "eng",
    "Name": "estimate"
  },
  {
    "Synset": "05803379-n",
    "Lang": "jpn",
    "Name": "見積り"
  },
  {
    "Synset": "05803379-n",
    "Lang": "jpn",
    "Name": "値踏み"
  }
]
```

Parameter | Type | Description
--|--|--
q|string|name (will be converted to lemma)

Key | Type | Description
--|--|--
Synset | String | synonym group name
Lang | String | language ("eng" or "jpn")
Name | String | synonym name

## Install

Zenrei is a single Go server (`webapp/`) that serves the API under `/v1` and the React frontend, which is embedded into the binary.

1. Build the index to `webapp/zenrei.idx` (see below)
2. Start the server: Run `docker-compose up --build`
3. Try access: http://localhost:8080/ and http://localhost:8080/v1/search?q=test

Build the index

The API serves from a single read-only index file (`zenrei.idx`, a few MB) instead of a database.

1. Clone repositories: Run `ruby retreiver.rb ruby` in `creator/`, and place the clones under `creator/data/<owner>/<repo>`
2. Extract names: Run `ruby parser.rb` in `creator/` (writes `names.jsonl`)
3. Build the index: Run `go run ./cmd/zenrei-index -o zenrei.idx ../creator/names.jsonl` in `webapp/`

`zenrei-index` also reads `names.bson` from a `mongodump` of the database used by older versions.

Development

1. Download `wnjpn.db.gz` (Japanese WordNet and English WordNet in an sqlite3 database) from https://github.com/bond-lab/wnja/releases/tag/v1.1, and extract it to `webapp/`
2. Clone golem at the commit go.mod pins: `git clone https://github.com/aaaton/golem.git webapp/golem && git -C webapp/golem checkout a9f1a1b6b185` (its dictionaries are stored with git-lfs)
3. Build the frontend once, as the server embeds it: Run `npm ci && npm run build` in `webapp/frontend/`
4. Start the server: Run `go run .` in `webapp/` (port 8080)
5. Start the frontend dev server: Run `npm run dev` in `webapp/frontend/`, which proxies `/v1` to port 8080
