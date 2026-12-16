# Aaqib OSS Contributions

A portfolio of shipped open-source work by `Aaqibhafeezkhan` , focused on practical engineering improvements, reliable software, and contributions merged into upstream projects.

**Highlights:** backend and API reliability · developer tooling · test quality · security · TypeScript/JavaScript · Java/JVM

[Featured work](#selected-engineering-work) · [Full contribution ledger](#verified-upstream-oss-contributions) · [Engineering themes](#engineering-themes)

## Contribution Snapshot

<table>
  <tr>
    <td align="center"><strong>614</strong><br/>Merged upstream PRs</td>
    <td align="center"><strong>276</strong><br/>External repositories</td>
    <td align="center"><strong>1166</strong><br/>Public authored PRs (high-water mark)</td>
  </tr>
</table>

The public authored-PR metric retains its highest previously observed public Search API count so a temporary drop in GitHub search results cannot lower the published total. The OSS ledger is backed by a committed historical dataset and only grows when new merged external PRs are discovered.
## Selected Engineering Work

<table>
  <tr>
    <td width="50%" valign="top">
      <strong>Concurrency &amp; Security</strong><br/>
      <a href="https://github.com/getsotto/sotto/pull/278">Prevent duplicate environment-share submissions</a><br/>
      Component-level concurrency protection with regression coverage.
    </td>
    <td width="50%" valign="top">
      <strong>Backend Reliability</strong><br/>
      <a href="https://github.com/getsotto/sotto/pull/252">Fix concurrent environment key rotation</a><br/>
      Addresses a concurrency edge case with regression coverage.
    </td>
  </tr>
  <tr>
    <td width="50%" valign="top">
      <strong>Java &amp; Spring Boot</strong><br/>
      <a href="https://github.com/arminazimi/evergreen/pull/1161">Add Spring Boot lifecycle rules and migration fixtures</a><br/>
      Documents supported versions, migration constraints, and upgrade verification steps.
    </td>
    <td width="50%" valign="top">
      <strong>JVM &amp; API Contracts</strong><br/>
      <a href="https://github.com/Sekelenao/Flinkboot/pull/143">Enforce non-null API behavior</a> · <a href="https://github.com/Sekelenao/Flinkboot/pull/144">Validate execution parallelism</a><br/>
      Makes API and execution constraints explicit.
    </td>
  </tr>
  <tr>
    <td width="50%" valign="top">
      <strong>TypeScript SDK Integration</strong><br/>
      <a href="https://github.com/Orbit-xyz/orbit-docs/pull/22">Add TypeScript SDK contract examples</a><br/>
      Adds SDK examples alongside CLI examples across contract reference pages.
    </td>
    <td width="50%" valign="top">
      <strong>Frontend Test Quality</strong><br/>
      <a href="https://github.com/adarshrkumar/ViaBay/pull/89">Add meaningful Playwright browser assertions</a><br/>
      Replaces placeholder checks with assertions for map rendering, vehicle markers, and redirects.
    </td>
  </tr>
  <tr>
    <td width="50%" valign="top">
      <strong>Integration Testing</strong><br/>
      <a href="https://github.com/BitanSarkar/coalesce-java/pull/19">Run Redis integration tests with Testcontainers</a><br/>
      Adds a container-backed Redis integration test job.
    </td>
    <td width="50%" valign="top">
      <strong>Authorization</strong><br/>
      <a href="https://github.com/TSKVenkat/osprey/pull/49">Add viewer role with route-level authorization</a><br/>
      Introduces a viewer role and enforces authorization at route boundaries.
    </td>
  </tr>
  <tr>
    <td width="50%" valign="top">
      <strong>Data &amp; Persistence</strong><br/>
      <a href="https://github.com/Bubblegunn/proactive-gate/pull/25">Add PostgreSQL-backed storage</a><br/>
      Includes atomic increments, TTL handling, and contract coverage.
    </td>
    <td width="50%" valign="top">
      <strong>AI Agent Reliability</strong><br/>
      <a href="https://github.com/GustavoBaranda/chatflow-agent/pull/69">Restore session state on cancellation</a><br/>
      Restores session history, active agent, and metadata when an asynchronous run is cancelled.
    </td>
  </tr>
  <tr>
    <td width="50%" valign="top">
      <strong>Developer Experience</strong><br/>
      <a href="https://github.com/getsotto/sotto/pull/275">Add stable JSON output</a><br/>
      Improves machine-readable CLI output and reporting workflows.
    </td>
    <td width="50%" valign="top">
      <strong>Open-Source Participation</strong><br/>
      <a href="https://github.com/firstcontributions/first-contributions/pull/123775">Add contributor entry to First Contributions</a><br/>
      A direct link to an early upstream contribution.
    </td>
  </tr>
  <tr>
    <td width="50%" valign="top">
      <strong>Property-Based Testing</strong><br/>
      <a href="https://github.com/thearchitect0x-glitch/ratchet/pull/13">Add property-based fuzz coverage for the MCP JSON-RPC parser</a><br/>
      Exercises parser edge cases with generated inputs.
    </td>
    <td width="50%" valign="top">
      <strong>Reusable Contract Testing</strong><br/>
      <a href="https://github.com/Bubblegunn/proactive-gate/pull/24">Publish the reusable store contract test suite</a><br/>
      Makes shared storage behavior easier to validate across implementations.
    </td>
  </tr>
</table>

Explore the complete verified ledger below for every counted merged upstream PR.
## Verified Upstream OSS Contributions

<details>
<summary>Browse all 614 merged pull requests</summary>

| Repository | PR | Technical contribution | Status |
|---|---:|---|---|
| [8f4e/8f4e](https://github.com/8f4e/8f4e) | [#1083](https://github.com/8f4e/8f4e/pull/1083) | docs: document nearestValue standard-library helper | Merged |
| [8f4e/8f4e](https://github.com/8f4e/8f4e) | [#1086](https://github.com/8f4e/8f4e/pull/1086) | fix(tokenizer): parse quoted strings before arithmetic | Merged |
| [8f4e/8f4e](https://github.com/8f4e/8f4e) | [#1214](https://github.com/8f4e/8f4e/pull/1214) | Add pointee start-address prefix | Merged |
| [8f4e/8f4e](https://github.com/8f4e/8f4e) | [#1488](https://github.com/8f4e/8f4e/pull/1488) | fix(editor): resolve inline memory directives on continued declarations | Merged |
| [aaliya1719/Odyssey](https://github.com/aaliya1719/Odyssey) | [#48](https://github.com/aaliya1719/Odyssey/pull/48) | Add theme-aware atmospheric backdrop to expedition trail | Merged |
| [aamirtechs/beforeyoupaste](https://github.com/aamirtechs/beforeyoupaste) | [#9](https://github.com/aamirtechs/beforeyoupaste/pull/9) | feat: add Aadhaar Verhoeff detector | Merged |
| [aamirtechs/beforeyoupaste](https://github.com/aamirtechs/beforeyoupaste) | [#10](https://github.com/aamirtechs/beforeyoupaste/pull/10) | Add labelled date of birth detector | Merged |
| [aamirtechs/beforeyoupaste](https://github.com/aamirtechs/beforeyoupaste) | [#11](https://github.com/aamirtechs/beforeyoupaste/pull/11) | fix(detectors): validate IBAN country lengths | Merged |
| [aamirtechs/ratecon-reader](https://github.com/aamirtechs/ratecon-reader) | [#6](https://github.com/aamirtechs/ratecon-reader/pull/6) | feat: add strict completeness checks for #4 | Merged |
| [abhi478jeetur-rgb/env-saaf](https://github.com/abhi478jeetur-rgb/env-saaf) | [#445](https://github.com/abhi478jeetur-rgb/env-saaf/pull/445) | fix: treat whitespace-only env values as unset | Merged |
| [abhi478jeetur-rgb/env-saaf](https://github.com/abhi478jeetur-rgb/env-saaf) | [#503](https://github.com/abhi478jeetur-rgb/env-saaf/pull/503) | Fix protocol-aware URL examples | Merged |
| [adarshrkumar/ViaBay](https://github.com/adarshrkumar/ViaBay) | [#89](https://github.com/adarshrkumar/ViaBay/pull/89) | test: add meaningful Playwright browser assertions (#87) | Merged |
| [adarshrkumar/ViaBay](https://github.com/adarshrkumar/ViaBay) | [#90](https://github.com/adarshrkumar/ViaBay/pull/90) | test: cover modal backdrop clicks under scroll and zoom (#84) | Merged |
| [adebayomoses/mcp-detector](https://github.com/adebayomoses/mcp-detector) | [#7](https://github.com/adebayomoses/mcp-detector/pull/7) | Add SARIF 2.1.0 report output | Merged |
| [adebayomoses/mcp-detector](https://github.com/adebayomoses/mcp-detector) | [#9](https://github.com/adebayomoses/mcp-detector/pull/9) | Improve web app accessibility | Merged |
| [adlerqa/wardeniq](https://github.com/adlerqa/wardeniq) | [#228](https://github.com/adlerqa/wardeniq/pull/228) | fix: handle installer runs without a tty | Merged |
| [adlerqa/wardeniq](https://github.com/adlerqa/wardeniq) | [#229](https://github.com/adlerqa/wardeniq/pull/229) | fix(config): make Ollama settings fields optional | Merged |
| [adlerqa/wardeniq](https://github.com/adlerqa/wardeniq) | [#297](https://github.com/adlerqa/wardeniq/pull/297) | fix(run.ps1): fail fast when Docker Compose build/start fails | Merged |
| [adlerqa/wardeniq](https://github.com/adlerqa/wardeniq) | [#298](https://github.com/adlerqa/wardeniq/pull/298) | fix(frontend): show provider-aware Embeddings and SMTP placeholders | Merged |
| [adlerqa/wardeniq](https://github.com/adlerqa/wardeniq) | [#299](https://github.com/adlerqa/wardeniq/pull/299) | fix(llm): reject non-finite timeouts and clarify timeout behavior | Merged |
| [Aepzie/cutline](https://github.com/Aepzie/cutline) | [#25](https://github.com/Aepzie/cutline/pull/25) | feat(render): highlight timed caption words | Merged |
| [afrigov/afrigov](https://github.com/afrigov/afrigov) | [#34](https://github.com/afrigov/afrigov/pull/34) | fix(pack): accurate Maasai shield in ke.svg | Merged |
| [afrigov/afrigov](https://github.com/afrigov/afrigov) | [#35](https://github.com/afrigov/afrigov/pull/35) | fix(pack): document Senegal NIN format | Merged |
| [afrigov/afrigov](https://github.com/afrigov/afrigov) | [#40](https://github.com/afrigov/afrigov/pull/40) | fix(pack): add Senegal flag star | Merged |
| [afrigov/afrigov](https://github.com/afrigov/afrigov) | [#41](https://github.com/afrigov/afrigov/pull/41) | Review French Senegal banner strings (#11) | Merged |
| [afrigov/afrigov](https://github.com/afrigov/afrigov) | [#42](https://github.com/afrigov/afrigov/pull/42) | Add Asante Twi strings for Ghana banner | Merged |
| [afrigov/afrigov](https://github.com/afrigov/afrigov) | [#43](https://github.com/afrigov/afrigov/pull/43) | feat(pack): add Tanzania country pack | Merged |
| [afrigov/afrigov](https://github.com/afrigov/afrigov) | [#44](https://github.com/afrigov/afrigov/pull/44) | feat(pack): add Uganda country pack | Merged |
| [afrigov/afrigov](https://github.com/afrigov/afrigov) | [#49](https://github.com/afrigov/afrigov/pull/49) | docs: add long-list filtering pattern | Merged |
| [afrigov/afrigov](https://github.com/afrigov/afrigov) | [#50](https://github.com/afrigov/afrigov/pull/50) | feat: add contents navigation component | Merged |
| [afrigov/afrigov](https://github.com/afrigov/afrigov) | [#51](https://github.com/afrigov/afrigov/pull/51) | docs: clarify header wrapping at tablet widths | Merged |
| [afrigov/afrigov](https://github.com/afrigov/afrigov) | [#52](https://github.com/afrigov/afrigov/pull/52) | feat(video): support direct files and captions | Merged |
| [afrigov/afrigov](https://github.com/afrigov/afrigov) | [#54](https://github.com/afrigov/afrigov/pull/54) | fix(pack): validate Tanzania NIN as 20 digits | Merged |
| [agentsmith-tools/maintainer-agent](https://github.com/agentsmith-tools/maintainer-agent) | [#249](https://github.com/agentsmith-tools/maintainer-agent/pull/249) | fix: preserve foreign systemd timer stamps | Merged |
| [agentsmith-tools/maintainer-agent](https://github.com/agentsmith-tools/maintainer-agent) | [#250](https://github.com/agentsmith-tools/maintainer-agent/pull/250) | fix: enable timers only for deployed profiles | Merged |
| [agevenkat/vagejs](https://github.com/agevenkat/vagejs) | [#8](https://github.com/agevenkat/vagejs/pull/8) | Fix/long title description warnings | Merged |
| [AkulTyagi11/StarStruck](https://github.com/AkulTyagi11/StarStruck) | [#7](https://github.com/AkulTyagi11/StarStruck/pull/7) | feat(themes): add Kanagawa Wave palette | Merged |
| [AkulTyagi11/StarStruck](https://github.com/AkulTyagi11/StarStruck) | [#9](https://github.com/AkulTyagi11/StarStruck/pull/9) | feat: add themed top languages card | Merged |
| [AkulTyagi11/StarStruck](https://github.com/AkulTyagi11/StarStruck) | [#10](https://github.com/AkulTyagi11/StarStruck/pull/10) | feat(themes): add Gruvbox Dark palette | Merged |
| [alok-108/phantom](https://github.com/alok-108/phantom) | [#41](https://github.com/alok-108/phantom/pull/41) | docs: add Hindi README and quickstart (#34) | Merged |
| [alok-108/phantom](https://github.com/alok-108/phantom) | [#285](https://github.com/alok-108/phantom/pull/285) | feat(completions): add Elvish tab completion | Merged |
| [AlphaIsYour/eno-qr-studio](https://github.com/AlphaIsYour/eno-qr-studio) | [#6](https://github.com/AlphaIsYour/eno-qr-studio/pull/6) | Add unit coverage for international phone and SMS encoding | Merged |
| [AmineChr54/MeetScribe](https://github.com/AmineChr54/MeetScribe) | [#64](https://github.com/AmineChr54/MeetScribe/pull/64) | Test/pure logic unit tests | Merged |
| [amirbena/code-review-skill](https://github.com/amirbena/code-review-skill) | [#835](https://github.com/amirbena/code-review-skill/pull/835) | test: use canonical REPO_ROOT in seven test files | Merged |
| [amirbena/code-review-skill](https://github.com/amirbena/code-review-skill) | [#836](https://github.com/amirbena/code-review-skill/pull/836) | test: make capability manifest schema checks exact | Merged |
| [AnayDhawan/UCIP](https://github.com/AnayDhawan/UCIP) | [#232](https://github.com/AnayDhawan/UCIP/pull/232) | fix: update indicator count to five | Merged |
| [AnayDhawan/UCIP](https://github.com/AnayDhawan/UCIP) | [#233](https://github.com/AnayDhawan/UCIP/pull/233) | fix: add root error boundaries and branded 404 | Merged |
| [AnayDhawan/UCIP](https://github.com/AnayDhawan/UCIP) | [#234](https://github.com/AnayDhawan/UCIP/pull/234) | fix: reject invalid API limits | Merged |
| [AnayDhawan/UCIP](https://github.com/AnayDhawan/UCIP) | [#235](https://github.com/AnayDhawan/UCIP/pull/235) | Fix/cells pagination total | Merged |
| [AnayDhawan/UCIP](https://github.com/AnayDhawan/UCIP) | [#236](https://github.com/AnayDhawan/UCIP/pull/236) | fix(embed): show rank uncertainty and data freshness | Merged |
| [AnayDhawan/UCIP](https://github.com/AnayDhawan/UCIP) | [#245](https://github.com/AnayDhawan/UCIP/pull/245) | test: cover supported client runtime versions | Merged |
| [anonhym/latelier](https://github.com/anonhym/latelier) | [#595](https://github.com/anonhym/latelier/pull/595) | test: reduce role queries in drawer tree coverage test (#550) | Merged |
| [anonhym/latelier](https://github.com/anonhym/latelier) | [#783](https://github.com/anonhym/latelier/pull/783) | fix(builder): wrap condition rows at narrow widths | Merged |
| [anonhym/latelier](https://github.com/anonhym/latelier) | [#784](https://github.com/anonhym/latelier/pull/784) | Keep navigator rows stable during pointer interactions | Merged |
| [answerLoops/answerLoops](https://github.com/answerLoops/answerLoops) | [#441](https://github.com/answerLoops/answerLoops/pull/441) | Feat/article supplied context usage | Merged |
| [answerLoops/answerLoops](https://github.com/answerLoops/answerLoops) | [#612](https://github.com/answerLoops/answerLoops/pull/612) | test(email): lock setup section mount-only fetches | Merged |
| [answerLoops/answerLoops](https://github.com/answerLoops/answerLoops) | [#846](https://github.com/answerLoops/answerLoops/pull/846) | fix(tickets): render Slack mrkdwn in ticket messages | Merged |
| [argus-code-scanning/argus-codescan-mcp](https://github.com/argus-code-scanning/argus-codescan-mcp) | [#155](https://github.com/argus-code-scanning/argus-codescan-mcp/pull/155) | feat(ml): detect direct LLM output flowing into dangerous sinks | Merged |
| [argus-code-scanning/argus-codescan-mcp](https://github.com/argus-code-scanning/argus-codescan-mcp) | [#253](https://github.com/argus-code-scanning/argus-codescan-mcp/pull/253) | feat(ml): detect unbounded LLM consumption | Merged |
| [argus-code-scanning/argus-codescan-mcp](https://github.com/argus-code-scanning/argus-codescan-mcp) | [#254](https://github.com/argus-code-scanning/argus-codescan-mcp/pull/254) | feat(scanner): detect ReDoS patterns in compiled regexes   Open PR creation page | Merged |
| [ArijitGupta-in/geo-core](https://github.com/ArijitGupta-in/geo-core) | [#5](https://github.com/ArijitGupta-in/geo-core/pull/5) | feat(validation): export decimal axis validators | Merged |
| [arminazimi/evergreen](https://github.com/arminazimi/evergreen) | [#1161](https://github.com/arminazimi/evergreen/pull/1161) | feat: add Spring Boot lifecycle rules and migration fixtures | Merged |
| [arminazimi/evergreen](https://github.com/arminazimi/evergreen) | [#1162](https://github.com/arminazimi/evergreen/pull/1162) | feat: add Markdown scan report format | Merged |
| [arthurlunkes/ferrix](https://github.com/arthurlunkes/ferrix) | [#44](https://github.com/arthurlunkes/ferrix/pull/44) | feat(frontend): add YAML syntax highlighting to config editor | Merged |
| [arudaev/THD-Room-Finder](https://github.com/arudaev/THD-Room-Finder) | [#46](https://github.com/arudaev/THD-Room-Finder/pull/46) | feat(data): add the THD programme and intake taxonomy | Merged |
| [ASDW51/DanmuFloat](https://github.com/ASDW51/DanmuFloat) | [#149](https://github.com/ASDW51/DanmuFloat/pull/149) | docs: 修复 PR 指南中的 CI 工作流链接 | Merged |
| [ashfall-sh/unripe](https://github.com/ashfall-sh/unripe) | [#7](https://github.com/ashfall-sh/unripe/pull/7) | feat: support Elixir mix.lock and Hex publish times | Merged |
| [AtiinLabs/Ito](https://github.com/AtiinLabs/Ito) | [#77](https://github.com/AtiinLabs/Ito/pull/77) | Fix Resume label for tracker-synced progress | Merged |
| [atomityhq/atomity-cms](https://github.com/atomityhq/atomity-cms) | [#14](https://github.com/atomityhq/atomity-cms/pull/14) | fix: return 415 for unsupported request media types | Merged |
| [Avenx-JS/avenx-js](https://github.com/Avenx-JS/avenx-js) | [#1794](https://github.com/Avenx-JS/avenx-js/pull/1794) | docs: explain keyed list reconciliation | Merged |
| [Avenx-JS/avenx-js](https://github.com/Avenx-JS/avenx-js) | [#1829](https://github.com/Avenx-JS/avenx-js/pull/1829) | fix(trace): replay redacted traces without false divergence | Merged |
| [Avenx-JS/avenx-js](https://github.com/Avenx-JS/avenx-js) | [#1930](https://github.com/Avenx-JS/avenx-js/pull/1930) | test(ci): guard diagnostic documentation against catalogue drift | Merged |
| [BaryoDev/Vouch](https://github.com/BaryoDev/Vouch) | [#5](https://github.com/BaryoDev/Vouch/pull/5) | fix: reject empty strings in containment assertions | Merged |
| [basitalisandhu/agent-config-audit](https://github.com/basitalisandhu/agent-config-audit) | [#23](https://github.com/basitalisandhu/agent-config-audit/pull/23) | docs: add false-positive issue form | Merged |
| [basitalisandhu/agent-config-audit](https://github.com/basitalisandhu/agent-config-audit) | [#25](https://github.com/basitalisandhu/agent-config-audit/pull/25) | feat: add baseline mode for existing findings | Merged |
| [bhargavchintam/llm-inference](https://github.com/bhargavchintam/llm-inference) | [#6](https://github.com/bhargavchintam/llm-inference/pull/6) | Serving/issue 2 chunked prefill | Merged |
| [bhargavchintam/llm-inference](https://github.com/bhargavchintam/llm-inference) | [#7](https://github.com/bhargavchintam/llm-inference/pull/7) | feat: implement multi-head latent attention | Merged |
| [BinaryBaconLabs/todo-app](https://github.com/BinaryBaconLabs/todo-app) | [#8](https://github.com/BinaryBaconLabs/todo-app/pull/8) | feat: add persistent dark mode toggle (#7) | Merged |
| [BinaryBaconLabs/todo-app](https://github.com/BinaryBaconLabs/todo-app) | [#10](https://github.com/BinaryBaconLabs/todo-app/pull/10) | Feat/issue 9 todo filters | Merged |
| [BinaryBaconLabs/todo-app](https://github.com/BinaryBaconLabs/todo-app) | [#31](https://github.com/BinaryBaconLabs/todo-app/pull/31) | Add text search for todos | Merged |
| [BinaryBaconLabs/todo-app](https://github.com/BinaryBaconLabs/todo-app) | [#40](https://github.com/BinaryBaconLabs/todo-app/pull/40) | feat: show todo counts on filter tabs | Merged |
| [BinaryBaconLabs/todo-app](https://github.com/BinaryBaconLabs/todo-app) | [#45](https://github.com/BinaryBaconLabs/todo-app/pull/45) | feat: highlight matching text in todo search results | Merged |
| [biolend83/tubehaus](https://github.com/biolend83/tubehaus) | [#28](https://github.com/biolend83/tubehaus/pull/28) | docs(deploy): add nginx reverse proxy example | Merged |
| [biolend83/tubehaus](https://github.com/biolend83/tubehaus) | [#29](https://github.com/biolend83/tubehaus/pull/29) | feat(player): remember playback speed between visits | Merged |
| [biolend83/tubehaus](https://github.com/biolend83/tubehaus) | [#30](https://github.com/biolend83/tubehaus/pull/30) | design(branding): give TubeHaus an original house-play icon | Merged |
| [biolend83/tubehaus](https://github.com/biolend83/tubehaus) | [#31](https://github.com/biolend83/tubehaus/pull/31) | i18n: polish Spanish translations for issue #5 | Merged |
| [BistaDinesh03/critique](https://github.com/BistaDinesh03/critique) | [#132](https://github.com/BistaDinesh03/critique/pull/132) | test: fail CI when frontend render tests lack Node | Merged |
| [BistaDinesh03/critique](https://github.com/BistaDinesh03/critique) | [#133](https://github.com/BistaDinesh03/critique/pull/133) | fix(projects): select latest active question portably | Merged |
| [BistaDinesh03/critique](https://github.com/BistaDinesh03/critique) | [#170](https://github.com/BistaDinesh03/critique/pull/170) | docs: remove stale localized README test counts | Merged |
| [BistaDinesh03/critique](https://github.com/BistaDinesh03/critique) | [#233](https://github.com/BistaDinesh03/critique/pull/233) | Docs/first contributor guide | Merged |
| [BistaDinesh03/critique](https://github.com/BistaDinesh03/critique) | [#235](https://github.com/BistaDinesh03/critique/pull/235) | test: cover Discover eligibility and pagination for #222 | Merged |
| [BitanSarkar/coalesce-java](https://github.com/BitanSarkar/coalesce-java) | [#19](https://github.com/BitanSarkar/coalesce-java/pull/19) | Run Redis integration tests with Testcontainers | Merged |
| [BitanSarkar/coalesce-java](https://github.com/BitanSarkar/coalesce-java) | [#20](https://github.com/BitanSarkar/coalesce-java/pull/20) | #10: Make the follower poll interval configurable | Merged |
| [blixvip/ai-broadcaster](https://github.com/blixvip/ai-broadcaster) | [#18](https://github.com/blixvip/ai-broadcaster/pull/18) | test: assert exact provider host list parity | Merged |
| [blixvip/easyedit](https://github.com/blixvip/easyedit) | [#56](https://github.com/blixvip/easyedit/pull/56) | fix(web): validate /api/new job options before spawning | Merged |
| [blixvip/easyedit](https://github.com/blixvip/easyedit) | [#59](https://github.com/blixvip/easyedit/pull/59) | Fix preview composition for --no-render builds | Merged |
| [blixvip/easyedit](https://github.com/blixvip/easyedit) | [#63](https://github.com/blixvip/easyedit/pull/63) | Fix batch QA report row parsing | Merged |
| [blixvip/GenMotion](https://github.com/blixvip/GenMotion) | [#18](https://github.com/blixvip/GenMotion/pull/18) | fix: make npm test work on Node 20 | Merged |
| [blixvip/html-anime](https://github.com/blixvip/html-anime) | [#47](https://github.com/blixvip/html-anime/pull/47) | chore: ignore generated film build output | Merged |
| [blixvip/MotionClone](https://github.com/blixvip/MotionClone) | [#33](https://github.com/blixvip/MotionClone/pull/33) | fix: validate pasted video URLs before creating projects | Merged |
| [blixvip/NullMotion](https://github.com/blixvip/NullMotion) | [#17](https://github.com/blixvip/NullMotion/pull/17) | feat: add frame-step keyboard shortcuts | Merged |
| [blixvip/NullMotion](https://github.com/blixvip/NullMotion) | [#18](https://github.com/blixvip/NullMotion/pull/18) | feat(export): show estimated time remaining | Merged |
| [blixvip/NullMotion](https://github.com/blixvip/NullMotion) | [#22](https://github.com/blixvip/NullMotion/pull/22) | fix: improve preview page accessibility | Merged |
| [blixvip/NullMotion](https://github.com/blixvip/NullMotion) | [#51](https://github.com/blixvip/NullMotion/pull/51) | test: comprehensively cover media streaming routes | Merged |
| [blixvip/NullMotion](https://github.com/blixvip/NullMotion) | [#79](https://github.com/blixvip/NullMotion/pull/79) | Stream MP4 exports directly to disk | Merged |
| [blixvip/stick](https://github.com/blixvip/stick) | [#18](https://github.com/blixvip/stick/pull/18) | Fix safeName output validation | Merged |
| [blixvip/thumbnail-studio](https://github.com/blixvip/thumbnail-studio) | [#19](https://github.com/blixvip/thumbnail-studio/pull/19) | fix(desktop): preserve keyboard focus when toggling favorites | Merged |
| [blorpleapp/blorple](https://github.com/blorpleapp/blorple) | [#392](https://github.com/blorpleapp/blorple/pull/392) | feat: localize skill details screen | Merged |
| [bolubo/checkpoint-governor](https://github.com/bolubo/checkpoint-governor) | [#86](https://github.com/bolubo/checkpoint-governor/pull/86) | fix(cdp): remove duplicate TargetLock definition | Merged |
| [bolubo/checkpoint-governor](https://github.com/bolubo/checkpoint-governor) | [#227](https://github.com/bolubo/checkpoint-governor/pull/227) | feat(waste): support explicit Megatron save intervals | Merged |
| [bolubo/checkpoint-governor](https://github.com/bolubo/checkpoint-governor) | [#229](https://github.com/bolubo/checkpoint-governor/pull/229) | test(python): measure step glue overhead at 100k steps | Merged |
| [bolubo/checkpoint-governor](https://github.com/bolubo/checkpoint-governor) | [#241](https://github.com/bolubo/checkpoint-governor/pull/241) | Add JSON output support to Python demo | Merged |
| [boromat/polanon](https://github.com/boromat/polanon) | [#26](https://github.com/boromat/polanon/pull/26) | fix(guards): mask Polish phones with bare 48 prefix | Merged |
| [brokspace/brok](https://github.com/brokspace/brok) | [#41](https://github.com/brokspace/brok/pull/41) | fix: preserve brok.yml comments when saving | Merged |
| [btclib-org/btclib-wallet](https://github.com/btclib-org/btclib-wallet) | [#1093](https://github.com/btclib-org/btclib-wallet/pull/1093) | Validate the exact confirmation target (closes #1091) | Merged |
| [btclib-org/seed-scan](https://github.com/btclib-org/seed-scan) | [#127](https://github.com/btclib-org/seed-scan/pull/127) | test: bound subprocess execution time | Merged |
| [btclib-org/seed-scan](https://github.com/btclib-org/seed-scan) | [#128](https://github.com/btclib-org/seed-scan/pull/128) | fix(identify): validate public input types | Merged |
| [Bubblegunn/ai-slop-linter](https://github.com/Bubblegunn/ai-slop-linter) | [#27](https://github.com/Bubblegunn/ai-slop-linter/pull/27) | Add pre-commit hooks for Markdown and commit messages | Merged |
| [Bubblegunn/ai-slop-linter](https://github.com/Bubblegunn/ai-slop-linter) | [#41](https://github.com/Bubblegunn/ai-slop-linter/pull/41) | feat: add SARIF output for code scanning | Merged |
| [Bubblegunn/ai-slop-linter](https://github.com/Bubblegunn/ai-slop-linter) | [#46](https://github.com/Bubblegunn/ai-slop-linter/pull/46) | Add reference markup residue rule (#14) | Merged |
| [Bubblegunn/ai-slop-linter](https://github.com/Bubblegunn/ai-slop-linter) | [#63](https://github.com/Bubblegunn/ai-slop-linter/pull/63) | fix: encode SARIF artifact URIs and repair schema URL | Merged |
| [Bubblegunn/ai-slop-linter](https://github.com/Bubblegunn/ai-slop-linter) | [#72](https://github.com/Bubblegunn/ai-slop-linter/pull/72) | fix: avoid bold-label findings on CV role lists (#8) | Merged |
| [Bubblegunn/ai-slop-linter](https://github.com/Bubblegunn/ai-slop-linter) | [#73](https://github.com/Bubblegunn/ai-slop-linter/pull/73) | docs(bench): define external linter comparison study | Merged |
| [Bubblegunn/ai-slop-linter](https://github.com/Bubblegunn/ai-slop-linter) | [#79](https://github.com/Bubblegunn/ai-slop-linter/pull/79) | feat: detect chatbot tracking parameters | Merged |
| [Bubblegunn/proactive-gate](https://github.com/Bubblegunn/proactive-gate) | [#3](https://github.com/Bubblegunn/proactive-gate/pull/3) | Add `SqliteStore` implementation | Merged |
| [Bubblegunn/proactive-gate](https://github.com/Bubblegunn/proactive-gate) | [#24](https://github.com/Bubblegunn/proactive-gate/pull/24) | Publish the reusable store contract test suite | Merged |
| [Bubblegunn/proactive-gate](https://github.com/Bubblegunn/proactive-gate) | [#25](https://github.com/Bubblegunn/proactive-gate/pull/25) | Add PostgreSQL-backed store implementation with atomic increments, TTL handling, and contract coverage | Merged |
| [Bubblegunn/proactive-gate](https://github.com/Bubblegunn/proactive-gate) | [#85](https://github.com/Bubblegunn/proactive-gate/pull/85) | docs: add adopter list and issue form (#67) | Merged |
| [Bubblegunn/product-engineer](https://github.com/Bubblegunn/product-engineer) | [#44](https://github.com/Bubblegunn/product-engineer/pull/44) | feat: add npm hook install command | Merged |
| [Bubblegunn/product-engineer](https://github.com/Bubblegunn/product-engineer) | [#46](https://github.com/Bubblegunn/product-engineer/pull/46) | feat(notes): generate customer changelog from commit blocks | Merged |
| [Bubblegunn/product-engineer](https://github.com/Bubblegunn/product-engineer) | [#49](https://github.com/Bubblegunn/product-engineer/pull/49) | Fix/check commits | Merged |
| [Bubblegunn/surviving-lines](https://github.com/Bubblegunn/surviving-lines) | [#43](https://github.com/Bubblegunn/surviving-lines/pull/43) | feat: add git subcommand executable alias | Merged |
| [Bubblegunn/surviving-lines](https://github.com/Bubblegunn/surviving-lines) | [#44](https://github.com/Bubblegunn/surviving-lines/pull/44) | feat: add author sorting by share gap (#30) | Merged |
| [Bytewave1/dkit](https://github.com/Bytewave1/dkit) | [#9](https://github.com/Bytewave1/dkit/pull/9) | ci: test dkit across Windows, macOS and Linux | Merged |
| [Bytewave1/dkit](https://github.com/Bytewave1/dkit) | [#11](https://github.com/Bytewave1/dkit/pull/11) | test: broaden CLI edge-case coverage (#8) | Merged |
| [Bytewave1/dkit](https://github.com/Bytewave1/dkit) | [#95](https://github.com/Bytewave1/dkit/pull/95) | docs: add GitHub issue forms and PR template | Merged |
| [Bytewave1/dkit](https://github.com/Bytewave1/dkit) | [#96](https://github.com/Bytewave1/dkit/pull/96) | feat: add guild configuration level lookups | Merged |
| [Cassiiopeia/projectops](https://github.com/Cassiiopeia/projectops) | [#1417](https://github.com/Cassiiopeia/projectops/pull/1417) | fix(usage-guard): resolve OMP cache and stable hook entrypoint | Merged |
| [cellrishi-code/claude-skills-atlas](https://github.com/cellrishi-code/claude-skills-atlas) | [#198](https://github.com/cellrishi-code/claude-skills-atlas/pull/198) | docs: add guide for maintainable skill tests | Merged |
| [cellrishi-code/claude-skills-atlas](https://github.com/cellrishi-code/claude-skills-atlas) | [#211](https://github.com/cellrishi-code/claude-skills-atlas/pull/211) | Add static smoke tests for documented examples | Merged |
| [cellrishi-code/claude-skills-atlas](https://github.com/cellrishi-code/claude-skills-atlas) | [#212](https://github.com/cellrishi-code/claude-skills-atlas/pull/212) | docs: add resource category READMEs | Merged |
| [chaoss/CollectOSS](https://github.com/chaoss/CollectOSS) | [#545](https://github.com/chaoss/CollectOSS/pull/545) | docs: fix sample database compose formatting | Merged |
| [chaoss/CollectOSS](https://github.com/chaoss/CollectOSS) | [#579](https://github.com/chaoss/CollectOSS/pull/579) | Add CI checks for database migrations | Merged |
| [chipfighter/context-attachment-manager](https://github.com/chipfighter/context-attachment-manager) | [#17](https://github.com/chipfighter/context-attachment-manager/pull/17) | Add custom endpoint troubleshooting checklist | Merged |
| [chocolatey-community/chocolatey-packages](https://github.com/chocolatey-community/chocolatey-packages) | [#2860](https://github.com/chocolatey-community/chocolatey-packages/pull/2860) | (nircmd) Document antivirus false-positive detections | Merged |
| [codekongdev/plz](https://github.com/codekongdev/plz) | [#43](https://github.com/codekongdev/plz/pull/43) | docs(plz-3d-explain): distinguish key reads from exfiltration | Merged |
| [codekongdev/plz](https://github.com/codekongdev/plz) | [#44](https://github.com/codekongdev/plz/pull/44) | docs(plz-3d-explain): clarify Python state persistence | Merged |
| [codepiyusss/open_source_issue_contribution](https://github.com/codepiyusss/open_source_issue_contribution) | [#162](https://github.com/codepiyusss/open_source_issue_contribution/pull/162) | Add Hypothesis property tests for issue #106 | Merged |
| [codepiyusss/open_source_issue_contribution](https://github.com/codepiyusss/open_source_issue_contribution) | [#165](https://github.com/codepiyusss/open_source_issue_contribution/pull/165) | Add deterministic dice roller command | Merged |
| [codepiyusss/open_source_issue_contribution](https://github.com/codepiyusss/open_source_issue_contribution) | [#166](https://github.com/codepiyusss/open_source_issue_contribution/pull/166) | Add age calculator command | Merged |
| [codercops/discord-bot](https://github.com/codercops/discord-bot) | [#29](https://github.com/codercops/discord-bot/pull/29) | fix: skip unchanged starter issue feed edits | Merged |
| [codercops/toolbelt](https://github.com/codercops/toolbelt) | [#332](https://github.com/codercops/toolbelt/pull/332) | fix(base64): report original invalid character positions | Merged |
| [ColinGPT9/clips-studio](https://github.com/ColinGPT9/clips-studio) | [#217](https://github.com/ColinGPT9/clips-studio/pull/217) | fix(i18n): translate UI attributes across components | Merged |
| [connabyss/bite](https://github.com/connabyss/bite) | [#414](https://github.com/connabyss/bite/pull/414) | fix(recent): stamp perfect share cards | Merged |
| [connabyss/bite](https://github.com/connabyss/bite) | [#430](https://github.com/connabyss/bite/pull/430) | feat: add Bite live pre-commit hook | Merged |
| [crbtgab/housing-records](https://github.com/crbtgab/housing-records) | [#7](https://github.com/crbtgab/housing-records/pull/7) | Fix/borough border hit testing | Merged |
| [crbtgab/housing-records](https://github.com/crbtgab/housing-records) | [#16](https://github.com/crbtgab/housing-records/pull/16) | feat(data): automate official source refresh workflow | Merged |
| [creatoan/scenet](https://github.com/creatoan/scenet) | [#156](https://github.com/creatoan/scenet/pull/156) | docs: explain building and checking comics in CI | Merged |
| [creatoan/scenet](https://github.com/creatoan/scenet) | [#206](https://github.com/creatoan/scenet/pull/206) | feat(cli): rebuild when source files change (`scenet build --watch`) (#78) | Merged |
| [creatoan/scenet](https://github.com/creatoan/scenet) | [#207](https://github.com/creatoan/scenet/pull/207) | docs: PDF print spike (#80) | Merged |
| [creatoan/scenet](https://github.com/creatoan/scenet) | [#479](https://github.com/creatoan/scenet/pull/479) | Report script directive faults at their lines | Merged |
| [creatoan/scenet](https://github.com/creatoan/scenet) | [#494](https://github.com/creatoan/scenet/pull/494) | Fix spoken caption accessibility labels | Merged |
| [cubrid-lab/cubrid-mcp-server](https://github.com/cubrid-lab/cubrid-mcp-server) | [#367](https://github.com/cubrid-lab/cubrid-mcp-server/pull/367) | test(config): cover whitespace around named selector | Merged |
| [cubrid-lab/cubrid-mcp-server](https://github.com/cubrid-lab/cubrid-mcp-server) | [#368](https://github.com/cubrid-lab/cubrid-mcp-server/pull/368) | test: cover a non-matching table-name filter | Merged |
| [DeandreT/ferrule](https://github.com/DeandreT/ferrule) | [#1120](https://github.com/DeandreT/ferrule/pull/1120) | feat(linux): add desktop and AppStream metadata | Merged |
| [deimos-hq/ratchet](https://github.com/deimos-hq/ratchet) | [#12](https://github.com/deimos-hq/ratchet/pull/12) | test: enforce source file headers | Merged |
| [deimos-hq/ratchet](https://github.com/deimos-hq/ratchet) | [#13](https://github.com/deimos-hq/ratchet/pull/13) | test: fuzz MCP JSON-RPC parser | Merged |
| [deimos-hq/ratchet](https://github.com/deimos-hq/ratchet) | [#83](https://github.com/deimos-hq/ratchet/pull/83) | test: add direct normalizeText property coverage | Merged |
| [deimos-hq/wardlatch](https://github.com/deimos-hq/wardlatch) | [#36](https://github.com/deimos-hq/wardlatch/pull/36) | test: add seeded property coverage for version comparison | Merged |
| [deimos-hq/wardlatch](https://github.com/deimos-hq/wardlatch) | [#40](https://github.com/deimos-hq/wardlatch/pull/40) | test: add seeded properties for hidden-character escaping | Merged |
| [dgesteves/onsystem](https://github.com/dgesteves/onsystem) | [#234](https://github.com/dgesteves/onsystem/pull/234) | fix: explain when no components are available | Merged |
| [dgesteves/signoff-ui](https://github.com/dgesteves/signoff-ui) | [#207](https://github.com/dgesteves/signoff-ui/pull/207) | test: cover reasoning stream and duration | Merged |
| [DhanushNehru/pdf-xss-checker](https://github.com/DhanushNehru/pdf-xss-checker) | [#19](https://github.com/DhanushNehru/pdf-xss-checker/pull/19) | fix: serialize pdf parsing across concurrent scans | Merged |
| [DHEENA0007/typebridge](https://github.com/DHEENA0007/typebridge) | [#6](https://github.com/DHEENA0007/typebridge/pull/6) | feat(cli): add dry-run previews and colorized drift diffs | Merged |
| [dheerajjha/mcp-migrate](https://github.com/dheerajjha/mcp-migrate) | [#367](https://github.com/dheerajjha/mcp-migrate/pull/367) | fix: use UTF-8 in findings renderer and tests | Merged |
| [dheerajjha/reviewer](https://github.com/dheerajjha/reviewer) | [#126](https://github.com/dheerajjha/reviewer/pull/126) | fix: choose the correct default compare base | Merged |
| [dheerajjha/reviewer](https://github.com/dheerajjha/reviewer) | [#134](https://github.com/dheerajjha/reviewer/pull/134) | fix: persist the review baseline commit for staleness checks | Merged |
| [DhruvHarani1/lyra](https://github.com/DhruvHarani1/lyra) | [#36](https://github.com/DhruvHarani1/lyra/pull/36) | feat: add optional Hindi and Punjabi lyric romanization | Merged |
| [DhruvHarani1/lyra](https://github.com/DhruvHarani1/lyra) | [#38](https://github.com/DhruvHarani1/lyra/pull/38) | feat(lyrics): add public-domain fallback for issue #2 | Merged |
| [DhruvHarani1/lyra](https://github.com/DhruvHarani1/lyra) | [#39](https://github.com/DhruvHarani1/lyra/pull/39) | fix(a11y): improve keyboard navigation in widget and settings | Merged |
| [DhruvHarani1/lyra](https://github.com/DhruvHarani1/lyra) | [#40](https://github.com/DhruvHarani1/lyra/pull/40) | feat: add Hindi UI translations for settings and shared screens | Merged |
| [DhruvHarani1/lyra](https://github.com/DhruvHarani1/lyra) | [#41](https://github.com/DhruvHarani1/lyra/pull/41) | fix(ui): improve light-theme contrast in settings | Merged |
| [DhruvHarani1/lyra](https://github.com/DhruvHarani1/lyra) | [#42](https://github.com/DhruvHarani1/lyra/pull/42) | Fix/issue 22 youtube control overlay | Merged |
| [DhruvHarani1/lyra](https://github.com/DhruvHarani1/lyra) | [#43](https://github.com/DhruvHarani1/lyra/pull/43) | Fix/issue 31 android compatibility report | Merged |
| [DhruvHarani1/lyra](https://github.com/DhruvHarani1/lyra) | [#44](https://github.com/DhruvHarani1/lyra/pull/44) | feat(studio): add deterministic motion backgrounds | Merged |
| [DhruvHarani1/lyra](https://github.com/DhruvHarani1/lyra) | [#59](https://github.com/DhruvHarani1/lyra/pull/59) | feat: add fullscreen keyboard shortcuts (#52) | Merged |
| [DhruvHarani1/lyra](https://github.com/DhruvHarani1/lyra) | [#63](https://github.com/DhruvHarani1/lyra/pull/63) | fix: prevent Indic lyric glyph clipping (#50) | Merged |
| [DhruvHarani1/lyra](https://github.com/DhruvHarani1/lyra) | [#64](https://github.com/DhruvHarani1/lyra/pull/64) | feat: add Focus and Auto fullscreen layouts (#49) | Merged |
| [DhruvHarani1/vega](https://github.com/DhruvHarani1/vega) | [#25](https://github.com/DhruvHarani1/vega/pull/25) | feat(library): recover unavailable local music files | Merged |
| [DhruvHarani1/vega](https://github.com/DhruvHarani1/vega) | [#26](https://github.com/DhruvHarani1/vega/pull/26) | Improve provider failure diagnostics and recovery | Merged |
| [DhruvHarani1/vega](https://github.com/DhruvHarani1/vega) | [#27](https://github.com/DhruvHarani1/vega/pull/27) | feat(playlists): import and export M3U8 and JSON playlists | Merged |
| [DhruvHarani1/vega](https://github.com/DhruvHarani1/vega) | [#28](https://github.com/DhruvHarani1/vega/pull/28) | Handle YouTube background pauses with tap to resume | Merged |
| [dhruvmojila/poincare-memory](https://github.com/dhruvmojila/poincare-memory) | [#8](https://github.com/dhruvmojila/poincare-memory/pull/8) | Add --root to the tree command | Merged |
| [dominikgobel/kern](https://github.com/dominikgobel/kern) | [#26](https://github.com/dominikgobel/kern/pull/26) | fix: insert Alt-modified characters | Merged |
| [dsx-ai-factory/workload-map](https://github.com/dsx-ai-factory/workload-map) | [#612](https://github.com/dsx-ai-factory/workload-map/pull/612) | Add API versions to `kli definitions -o wide` | Merged |
| [Edwin-metcalf/MetCode](https://github.com/Edwin-metcalf/MetCode) | [#64](https://github.com/Edwin-metcalf/MetCode/pull/64) | Add --help and -h CLI usage output | Merged |
| [eklavya2201/breakinggood](https://github.com/eklavya2201/breakinggood) | [#7](https://github.com/eklavya2201/breakinggood/pull/7) | test: cover dependency scanner findings | Merged |
| [eklavya2201/breakinggood](https://github.com/eklavya2201/breakinggood) | [#8](https://github.com/eklavya2201/breakinggood/pull/8) | fix: detect browser challenge pages during capture | Merged |
| [eklavya2201/breakinggood](https://github.com/eklavya2201/breakinggood) | [#86](https://github.com/eklavya2201/breakinggood/pull/86) | test: cover OpenAI-compatible SSE parsing | Merged |
| [eklavya2201/breakinggood](https://github.com/eklavya2201/breakinggood) | [#87](https://github.com/eklavya2201/breakinggood/pull/87) | fix: support multilingual cookie consent banners | Merged |
| [eklavya2201/breakinggood](https://github.com/eklavya2201/breakinggood) | [#88](https://github.com/eklavya2201/breakinggood/pull/88) | feat: capture root CSS custom properties | Merged |
| [elimu-ai/VoltAir](https://github.com/elimu-ai/VoltAir) | [#91](https://github.com/elimu-ai/VoltAir/pull/91) | Update Android package name to ai.elimu.voltair | Merged |
| [embedcatalog/embedcatalog](https://github.com/embedcatalog/embedcatalog) | [#26](https://github.com/embedcatalog/embedcatalog/pull/26) | Add Discord to footer social links | Merged |
| [embedcatalog/embedcatalog](https://github.com/embedcatalog/embedcatalog) | [#27](https://github.com/embedcatalog/embedcatalog/pull/27) | Add social media icons to public profiles | Merged |
| [embedcatalog/embedcatalog](https://github.com/embedcatalog/embedcatalog) | [#28](https://github.com/embedcatalog/embedcatalog/pull/28) | Add a smooth scroll-to-top button | Merged |
| [embedcatalog/embedcatalog](https://github.com/embedcatalog/embedcatalog) | [#29](https://github.com/embedcatalog/embedcatalog/pull/29) | Add projects tab to public profiles | Merged |
| [emorgan33/worldforge](https://github.com/emorgan33/worldforge) | [#36](https://github.com/emorgan33/worldforge/pull/36) | Draft D&D 5e character sheet paper-inspired layout | Merged |
| [endercodezz/BYDLO](https://github.com/endercodezz/BYDLO) | [#471](https://github.com/endercodezz/BYDLO/pull/471) | Update setup-dotnet to v6.1.0 | Merged |
| [enlike21/ClimbUp](https://github.com/enlike21/ClimbUp) | [#27](https://github.com/enlike21/ClimbUp/pull/27) | Mantener el foco del teclado dentro del menú de pausa | Merged |
| [enlike21/ClimbUp](https://github.com/enlike21/ClimbUp) | [#31](https://github.com/enlike21/ClimbUp/pull/31) | Añadir tests unitarios para StatisticsService | Merged |
| [Erfouni/solidworks-GPT-plugin](https://github.com/Erfouni/solidworks-GPT-plugin) | [#29](https://github.com/Erfouni/solidworks-GPT-plugin/pull/29) | Fix/issue 26 feedback host validation | Merged |
| [eugenioenko/ttt](https://github.com/eugenioenko/ttt) | [#1237](https://github.com/eugenioenko/ttt/pull/1237) | test(e2e): isolate find-bar clipboard test | Merged |
| [eugenioenko/ttt](https://github.com/eugenioenko/ttt) | [#1288](https://github.com/eugenioenko/ttt/pull/1288) | fix(plugin): clean up debug plugin replacements | Merged |
| [eugenioenko/ttt](https://github.com/eugenioenko/ttt) | [#1411](https://github.com/eugenioenko/ttt/pull/1411) | feat: prompt to create missing save directories | Merged |
| [eyadstein/leaklens](https://github.com/eyadstein/leaklens) | [#59](https://github.com/eyadstein/leaklens/pull/59) | Add CITATION.cff for GitHub citation metadata | Merged |
| [eyadstein/leaklens](https://github.com/eyadstein/leaklens) | [#111](https://github.com/eyadstein/leaklens/pull/111) | feat(cli): color severity labels in terminal output | Merged |
| [eyadstein/leaklens](https://github.com/eyadstein/leaklens) | [#565](https://github.com/eyadstein/leaklens/pull/565) | Detect future-looking rolling and lag features | Merged |
| [eyadstein/leaklens](https://github.com/eyadstein/leaklens) | [#566](https://github.com/eyadstein/leaklens/pull/566) | Add fail-under input to GitHub Action | Merged |
| [eyadstein/leaklens](https://github.com/eyadstein/leaklens) | [#567](https://github.com/eyadstein/leaklens/pull/567) | docs: add manual release checklist issue template | Merged |
| [eyadstein/leaklens](https://github.com/eyadstein/leaklens) | [#568](https://github.com/eyadstein/leaklens/pull/568) | test: cover RTL explanation output | Merged |
| [eyadstein/leaklens](https://github.com/eyadstein/leaklens) | [#569](https://github.com/eyadstein/leaklens/pull/569) | test: add prompt rendering golden files | Merged |
| [eyadstein/leaklens](https://github.com/eyadstein/leaklens) | [#651](https://github.com/eyadstein/leaklens/pull/651) | feat(readers): support JSONL and NDJSON datasets | Merged |
| [eyadstein/leaklens](https://github.com/eyadstein/leaklens) | [#652](https://github.com/eyadstein/leaklens/pull/652) | ci(release): validate citation release date | Merged |
| [fatihserhatturan/noCap](https://github.com/fatihserhatturan/noCap) | [#24](https://github.com/fatihserhatturan/noCap/pull/24) | feat: export report as PNG | Merged |
| [featherpanel-com/translations](https://github.com/featherpanel-com/translations) | [#14](https://github.com/featherpanel-com/translations/pull/14) | docs: correct README clone and sync instructions | Merged |
| [feimacode/open-design-agent-kit](https://github.com/feimacode/open-design-agent-kit) | [#58](https://github.com/feimacode/open-design-agent-kit/pull/58) | docs: update bundled content counts | Merged |
| [feimacode/open-design-agent-kit](https://github.com/feimacode/open-design-agent-kit) | [#59](https://github.com/feimacode/open-design-agent-kit/pull/59) | Feat/issue 48 pinterest pin format | Merged |
| [Fidelis900/soroban-starter-kit](https://github.com/Fidelis900/soroban-starter-kit) | [#1545](https://github.com/Fidelis900/soroban-starter-kit/pull/1545) | ci: enforce optimized Soroban WASM size budget | Merged |
| [firstcontributions/first-contributions](https://github.com/firstcontributions/first-contributions) | [#123775](https://github.com/firstcontributions/first-contributions/pull/123775) | Add Aaqibhafeez Khan to Contributors list | Merged |
| [firstcontributions/first-contributions](https://github.com/firstcontributions/first-contributions) | [#128079](https://github.com/firstcontributions/first-contributions/pull/128079) | Add aaqibhafeez khan to contributors | Merged |
| [flisk-sh/flisk](https://github.com/flisk-sh/flisk) | [#4742](https://github.com/flisk-sh/flisk/pull/4742) | docs(schema): describe health check and ulimit fields | Merged |
| [flisk-sh/flisk](https://github.com/flisk-sh/flisk) | [#4743](https://github.com/flisk-sh/flisk/pull/4743) | fix(open): fail promptly when no native run is active | Merged |
| [flisk-sh/flisk](https://github.com/flisk-sh/flisk) | [#4758](https://github.com/flisk-sh/flisk/pull/4758) | fix(cli): emit one JSON result for up wait | Merged |
| [flisk-sh/run-my-agents](https://github.com/flisk-sh/run-my-agents) | [#80](https://github.com/flisk-sh/run-my-agents/pull/80) | test(hook): add node:test suite for check.mjs | Merged |
| [flisk-sh/run-my-agents](https://github.com/flisk-sh/run-my-agents) | [#431](https://github.com/flisk-sh/run-my-agents/pull/431) | test(hook): cover token limit model downgrade helpers | Merged |
| [flisk-sh/run-my-agents](https://github.com/flisk-sh/run-my-agents) | [#432](https://github.com/flisk-sh/run-my-agents/pull/432) | docs: add contributor setup and development guide | Merged |
| [fork-commit-merge/fork-commit-merge](https://github.com/fork-commit-merge/fork-commit-merge) | [#8610](https://github.com/fork-commit-merge/fork-commit-merge/pull/8610) | Implement TypeScript product listing and filters | Merged |
| [ForNeVeR/Fabricator](https://github.com/ForNeVeR/Fabricator) | [#116](https://github.com/ForNeVeR/Fabricator/pull/116) | Document required DigitalOcean domain:update scope | Merged |
| [Foxworks-Studios/riftward](https://github.com/Foxworks-Studios/riftward) | [#19](https://github.com/Foxworks-Studios/riftward/pull/19) | fix(combat): expire abandoned prepared moves | Merged |
| [francordel/kdemos](https://github.com/francordel/kdemos) | [#16](https://github.com/francordel/kdemos/pull/16) | test: cover Cloudflare input validators | Merged |
| [francordel/kdemos](https://github.com/francordel/kdemos) | [#17](https://github.com/francordel/kdemos/pull/17) | fix: contract Catalan date prepositions | Merged |
| [francordel/kdemos](https://github.com/francordel/kdemos) | [#19](https://github.com/francordel/kdemos/pull/19) | test: enforce translation key parity | Merged |
| [francordel/kdemos](https://github.com/francordel/kdemos) | [#32](https://github.com/francordel/kdemos/pull/32) | fix: add accessible labels to icon-only buttons | Merged |
| [francordel/kdemos](https://github.com/francordel/kdemos) | [#33](https://github.com/francordel/kdemos/pull/33) | refactor(i18n): extract English and Spanish translations | Merged |
| [freddychoudja/kliz-](https://github.com/freddychoudja/kliz-) | [#46](https://github.com/freddychoudja/kliz-/pull/46) | fix(packaging): align setuptools with PEP 639 metadata | Merged |
| [G4SBO/PatchLight](https://github.com/G4SBO/PatchLight) | [#5](https://github.com/G4SBO/PatchLight/pull/5) | feat: add BleepingComputer news feed | Merged |
| [gabrielmongefranco/privatium](https://github.com/gabrielmongefranco/privatium) | [#81](https://github.com/gabrielmongefranco/privatium/pull/81) | Upgrade GitHub Actions to Node 24 | Merged |
| [gabrielmongefranco/privatium](https://github.com/gabrielmongefranco/privatium) | [#94](https://github.com/gabrielmongefranco/privatium/pull/94) | Fix/52 directory sizes | Merged |
| [gabrielmongefranco/privatium](https://github.com/gabrielmongefranco/privatium) | [#95](https://github.com/gabrielmongefranco/privatium/pull/95) | feat: give launcher an app-store layout | Merged |
| [gabrielvieiraf/finitemonkey](https://github.com/gabrielvieiraf/finitemonkey) | [#129](https://github.com/gabrielvieiraf/finitemonkey/pull/129) | docs(generators): add workflow and flow templates | Merged |
| [Gautam-aman/ResQNet](https://github.com/Gautam-aman/ResQNet) | [#55](https://github.com/Gautam-aman/ResQNet/pull/55) | docs: correct beta installation release assets | Merged |
| [getsotto/sotto](https://github.com/getsotto/sotto) | [#252](https://github.com/getsotto/sotto/pull/252) | Fix concurrent environment key rotation | Merged |
| [getsotto/sotto](https://github.com/getsotto/sotto) | [#275](https://github.com/getsotto/sotto/pull/275) | Fix/250 env ls json | Merged |
| [getsotto/sotto](https://github.com/getsotto/sotto) | [#278](https://github.com/getsotto/sotto/pull/278) | fix(web): prevent duplicate environment shares | Merged |
| [getsotto/sotto](https://github.com/getsotto/sotto) | [#852](https://github.com/getsotto/sotto/pull/852) | fix(cli): include config path in read errors | Merged |
| [ggfto/DroidDeck](https://github.com/ggfto/DroidDeck) | [#12](https://github.com/ggfto/DroidDeck/pull/12) | feat(i18n): add Hindi language option | Merged |
| [GianlucaBave/murmury](https://github.com/GianlucaBave/murmury) | [#15](https://github.com/GianlucaBave/murmury/pull/15) | Add Ollama and LM Studio local providers | Merged |
| [GianlucaBave/murmury](https://github.com/GianlucaBave/murmury) | [#127](https://github.com/GianlucaBave/murmury/pull/127) | feat: make unambiguous source tags clickable | Merged |
| [GillMacedo/racesift](https://github.com/GillMacedo/racesift) | [#11](https://github.com/GillMacedo/racesift/pull/11) | test: cover Windows race report paths | Merged |
| [gmi-software/react-native-better-maps](https://github.com/gmi-software/react-native-better-maps) | [#201](https://github.com/gmi-software/react-native-better-maps/pull/201) | fix(ios): ignore marker long presses on Apple Maps | Merged |
| [gmi-software/react-native-better-maps](https://github.com/gmi-software/react-native-better-maps) | [#202](https://github.com/gmi-software/react-native-better-maps/pull/202) | fix(ios): expose localized provider configuration errors | Merged |
| [got-a-page/website](https://github.com/got-a-page/website) | [#21](https://github.com/got-a-page/website/pull/21) | feat: add answer-engine metadata and llms.txt | Merged |
| [got-a-page/website](https://github.com/got-a-page/website) | [#30](https://github.com/got-a-page/website/pull/30) | feat: add sitemap and canonical page metadata | Merged |
| [GotinhaAzul/Drops](https://github.com/GotinhaAzul/Drops) | [#24](https://github.com/GotinhaAzul/Drops/pull/24) | feat: unify Drops command names and expose version | Merged |
| [GotUrBack-Public/MForce-Enhanced-Framework](https://github.com/GotUrBack-Public/MForce-Enhanced-Framework) | [#77](https://github.com/GotUrBack-Public/MForce-Enhanced-Framework/pull/77) | test: check module help metadata completeness | Merged |
| [GuiDobelin/citerag](https://github.com/GuiDobelin/citerag) | [#21](https://github.com/GuiDobelin/citerag/pull/21) | Add per-query retrieval mode selection | Merged |
| [GustavoBaranda/chatflow-agent](https://github.com/GustavoBaranda/chatflow-agent) | [#69](https://github.com/GustavoBaranda/chatflow-agent/pull/69) | fix: restore session state on cancellation | Merged |
| [HafidIdrissi/Time-Tracker](https://github.com/HafidIdrissi/Time-Tracker) | [#309](https://github.com/HafidIdrissi/Time-Tracker/pull/309) | docs: explain longest active session with worked example | Merged |
| [HafidIdrissi/Time-Tracker](https://github.com/HafidIdrissi/Time-Tracker) | [#377](https://github.com/HafidIdrissi/Time-Tracker/pull/377) | test(preferences): reject invalid choices before file writes | Merged |
| [HafidIdrissi/Time-Tracker](https://github.com/HafidIdrissi/Time-Tracker) | [#393](https://github.com/HafidIdrissi/Time-Tracker/pull/393) | docs: add read-only SQLite backup walkthrough | Merged |
| [hayagrivai-labs/sciproof](https://github.com/hayagrivai-labs/sciproof) | [#99](https://github.com/hayagrivai-labs/sciproof/pull/99) | docs: add shell pipeline reproducibility tutorial | Merged |
| [hayagrivai-labs/sciproof](https://github.com/hayagrivai-labs/sciproof) | [#257](https://github.com/hayagrivai-labs/sciproof/pull/257) | Add tests for manifest output validation | Merged |
| [hayagrivai-labs/sciproof](https://github.com/hayagrivai-labs/sciproof) | [#331](https://github.com/hayagrivai-labs/sciproof/pull/331) | fix: make chain-of-custody violations fail pipeline verification | Merged |
| [hayagrivai-labs/sciproof](https://github.com/hayagrivai-labs/sciproof) | [#332](https://github.com/hayagrivai-labs/sciproof/pull/332) | feat: support claims on TSV outputs | Merged |
| [helalrules7/tibyan](https://github.com/helalrules7/tibyan) | [#42](https://github.com/helalrules7/tibyan/pull/42) | fix(mushaf): include Saheeh translation version in credits | Merged |
| [hexlet-components/ru-my-first-pullrequest](https://github.com/hexlet-components/ru-my-first-pullrequest) | [#5677](https://github.com/hexlet-components/ru-my-first-pullrequest/pull/5677) | docs: add contributor greeting | Merged |
| [higher-kinded-j/higher-kinded-j](https://github.com/higher-kinded-j/higher-kinded-j) | [#1157](https://github.com/higher-kinded-j/higher-kinded-j/pull/1157) | docs(glossary): add IdPath, LazyPath and OptionalPath entries | Merged |
| [Hosein-imani/hybrid-recommendation-system](https://github.com/Hosein-imani/hybrid-recommendation-system) | [#6](https://github.com/Hosein-imani/hybrid-recommendation-system/pull/6) | docs: document editable installation for issue #5 | Merged |
| [Hosein-imani/hybrid-recommendation-system](https://github.com/Hosein-imani/hybrid-recommendation-system) | [#9](https://github.com/Hosein-imani/hybrid-recommendation-system/pull/9) | fix: handle unknown seed movie titles gracefully | Merged |
| [Hosein-imani/hybrid-recommendation-system](https://github.com/Hosein-imani/hybrid-recommendation-system) | [#24](https://github.com/Hosein-imani/hybrid-recommendation-system/pull/24) | fix(collaborative): handle empty recommendation candidates | Merged |
| [Hosein-imani/hybrid-recommendation-system](https://github.com/Hosein-imani/hybrid-recommendation-system) | [#25](https://github.com/Hosein-imani/hybrid-recommendation-system/pull/25) | fix: validate hybrid section category consistency | Merged |
| [Hosein-imani/hybrid-recommendation-system](https://github.com/Hosein-imani/hybrid-recommendation-system) | [#26](https://github.com/Hosein-imani/hybrid-recommendation-system/pull/26) | Feat/issue 15 single signal recommendations | Merged |
| [Hosein-imani/hybrid-recommendation-system](https://github.com/Hosein-imani/hybrid-recommendation-system) | [#27](https://github.com/Hosein-imani/hybrid-recommendation-system/pull/27) | Feat/issue 17 held out ranking evaluation | Merged |
| [hslee16/Archy](https://github.com/hslee16/Archy) | [#816](https://github.com/hslee16/Archy/pull/816) | test(affected): cover question mark path separator boundary | Merged |
| [hslee16/Archy](https://github.com/hslee16/Archy) | [#997](https://github.com/hslee16/Archy/pull/997) | fix(bench): parse quoted and spaced diff paths | Merged |
| [hslee16/Archy](https://github.com/hslee16/Archy) | [#998](https://github.com/hslee16/Archy/pull/998) | fix(install): preflight every uninstall target | Merged |
| [Huerte/algo-solutions](https://github.com/Huerte/algo-solutions) | [#129](https://github.com/Huerte/algo-solutions/pull/129) | docs: clarify solution directory structure | Merged |
| [Huerte/algo-solutions](https://github.com/Huerte/algo-solutions) | [#132](https://github.com/Huerte/algo-solutions/pull/132) | docs: tag ten solutions by algorithm topic | Merged |
| [Huerte/algo-solutions](https://github.com/Huerte/algo-solutions) | [#133](https://github.com/Huerte/algo-solutions/pull/133) | test: add edge cases for letter percentage solution | Merged |
| [Huerte/algo-solutions](https://github.com/Huerte/algo-solutions) | [#146](https://github.com/Huerte/algo-solutions/pull/146) | docs: add issue and pull request templates | Merged |
| [Huerte/algo-solutions](https://github.com/Huerte/algo-solutions) | [#147](https://github.com/Huerte/algo-solutions/pull/147) | docs(python): add type hints and docstrings to solutions | Merged |
| [Huerte/algo-solutions](https://github.com/Huerte/algo-solutions) | [#148](https://github.com/Huerte/algo-solutions/pull/148) | docs(python): add complexity notes to solutions | Merged |
| [Huerte/algo-solutions](https://github.com/Huerte/algo-solutions) | [#155](https://github.com/Huerte/algo-solutions/pull/155) | ci: validate headers in changed solution files | Merged |
| [Huerte/algo-solutions](https://github.com/Huerte/algo-solutions) | [#156](https://github.com/Huerte/algo-solutions/pull/156) | test: add sort012 edge-case assertions | Merged |
| [Huerte/algo-solutions](https://github.com/Huerte/algo-solutions) | [#190](https://github.com/Huerte/algo-solutions/pull/190) | feat: Add Valid Parentheses solutions in Python, JavaScript, and Java | Merged |
| [Huerte/algo-solutions](https://github.com/Huerte/algo-solutions) | [#245](https://github.com/Huerte/algo-solutions/pull/245) | docs: add source link to practice122 keypad phone simulator | Merged |
| [Huerte/algo-solutions](https://github.com/Huerte/algo-solutions) | [#246](https://github.com/Huerte/algo-solutions/pull/246) | feat: port alternating digit sum solution to javascript | Merged |
| [Huerte/algo-solutions](https://github.com/Huerte/algo-solutions) | [#247](https://github.com/Huerte/algo-solutions/pull/247) | feat: add searchable GitHub Pages site for solutions | Merged |
| [Huerte/algo-solutions](https://github.com/Huerte/algo-solutions) | [#262](https://github.com/Huerte/algo-solutions/pull/262) | Fix passphrase shifting and per-word casing | Merged |
| [Huerte/algo-solutions](https://github.com/Huerte/algo-solutions) | [#264](https://github.com/Huerte/algo-solutions/pull/264) | docs: add prefixCount docstring | Merged |
| [Huerte/algo-solutions](https://github.com/Huerte/algo-solutions) | [#284](https://github.com/Huerte/algo-solutions/pull/284) | Optimize N-Queens II using bitmasks | Merged |
| [Huerte/algo-solutions](https://github.com/Huerte/algo-solutions) | [#355](https://github.com/Huerte/algo-solutions/pull/355) | Fix longest consecutive sequence solution | Merged |
| [Huerte/algo-solutions](https://github.com/Huerte/algo-solutions) | [#356](https://github.com/Huerte/algo-solutions/pull/356) | Fix move zeroes solution | Merged |
| [Huerte/algo-solutions](https://github.com/Huerte/algo-solutions) | [#357](https://github.com/Huerte/algo-solutions/pull/357) | Optimize remove parentheses solution | Merged |
| [Huerte/algo-solutions](https://github.com/Huerte/algo-solutions) | [#446](https://github.com/Huerte/algo-solutions/pull/446) | Fix character triangle leading spacing | Merged |
| [Huerte/algo-solutions](https://github.com/Huerte/algo-solutions) | [#447](https://github.com/Huerte/algo-solutions/pull/447) | Fix Bigger Price ordering and duplicate handling | Merged |
| [Huerte/algo-solutions](https://github.com/Huerte/algo-solutions) | [#527](https://github.com/Huerte/algo-solutions/pull/527) | Fix Merge Intervals handling of nested ranges | Merged |
| [Huseynteymurzade28/tuiba](https://github.com/Huseynteymurzade28/tuiba) | [#97](https://github.com/Huseynteymurzade28/tuiba/pull/97) | Add cargo-binstall release metadata | Merged |
| [Huseynteymurzade28/tuiba](https://github.com/Huseynteymurzade28/tuiba) | [#99](https://github.com/Huseynteymurzade28/tuiba/pull/99) | Feat/configurable colour themes | Merged |
| [Huseynteymurzade28/tuiba](https://github.com/Huseynteymurzade28/tuiba) | [#100](https://github.com/Huseynteymurzade28/tuiba/pull/100) | packaging: add Nix flake | Merged |
| [Huseynteymurzade28/tuiba](https://github.com/Huseynteymurzade28/tuiba) | [#116](https://github.com/Huseynteymurzade28/tuiba/pull/116) | docs: add tested game compatibility list | Merged |
| [hydope/chunkcite](https://github.com/hydope/chunkcite) | [#5](https://github.com/hydope/chunkcite/pull/5) | Expose verification threshold in CLI | Merged |
| [ika100/sdlc-foundry](https://github.com/ika100/sdlc-foundry) | [#306](https://github.com/ika100/sdlc-foundry/pull/306) | fix(cplat): resolve sibling component clones (#272) | Merged |
| [isaaclins/taskboard](https://github.com/isaaclins/taskboard) | [#13](https://github.com/isaaclins/taskboard/pull/13) | Fix issue 6 mobile topbar | Merged |
| [ismayilzeynal/tabulint-oss-az](https://github.com/ismayilzeynal/tabulint-oss-az) | [#26](https://github.com/ismayilzeynal/tabulint-oss-az/pull/26) | Improve boolean type inference for textual literals | Merged |
| [ismayilzeynal/tabulint-oss-az](https://github.com/ismayilzeynal/tabulint-oss-az) | [#27](https://github.com/ismayilzeynal/tabulint-oss-az/pull/27) | Add CLI quiet mode | Merged |
| [ismayilzeynal/tabulint-oss-az](https://github.com/ismayilzeynal/tabulint-oss-az) | [#28](https://github.com/ismayilzeynal/tabulint-oss-az/pull/28) | Add CLI report output file option | Merged |
| [ismayilzeynal/tabulint-oss-az](https://github.com/ismayilzeynal/tabulint-oss-az) | [#29](https://github.com/ismayilzeynal/tabulint-oss-az/pull/29) | Add CSV delimiter option | Merged |
| [ismayilzeynal/tabulint-oss-az](https://github.com/ismayilzeynal/tabulint-oss-az) | [#30](https://github.com/ismayilzeynal/tabulint-oss-az/pull/30) | Task 05 jsonl ndjson | Merged |
| [ismayilzeynal/tabulint-oss-az](https://github.com/ismayilzeynal/tabulint-oss-az) | [#31](https://github.com/ismayilzeynal/tabulint-oss-az/pull/31) | Add machine-readable JSON report output | Merged |
| [ismayilzeynal/tabulint-oss-az](https://github.com/ismayilzeynal/tabulint-oss-az) | [#39](https://github.com/ismayilzeynal/tabulint-oss-az/pull/39) | Add configurable input encoding | Merged |
| [ismayilzeynal/tabulint-oss-az](https://github.com/ismayilzeynal/tabulint-oss-az) | [#60](https://github.com/ismayilzeynal/tabulint-oss-az/pull/60) | Add string-length validation rules | Merged |
| [JackFurton/who-would-build-a-kernel-in-java](https://github.com/JackFurton/who-would-build-a-kernel-in-java) | [#211](https://github.com/JackFurton/who-would-build-a-kernel-in-java/pull/211) | Implement getcwd system call (#208) | Merged |
| [JackFurton/who-would-build-a-kernel-in-java](https://github.com/JackFurton/who-would-build-a-kernel-in-java) | [#212](https://github.com/JackFurton/who-would-build-a-kernel-in-java/pull/212) | Handle Ctrl-C at the shell prompt (#209) | Merged |
| [JackFurton/who-would-build-a-kernel-in-java](https://github.com/JackFurton/who-would-build-a-kernel-in-java) | [#241](https://github.com/JackFurton/who-would-build-a-kernel-in-java/pull/241) | feat: add hexadecimal floating-point formatting | Merged |
| [JackFurton/who-would-build-a-kernel-in-java](https://github.com/JackFurton/who-would-build-a-kernel-in-java) | [#247](https://github.com/JackFurton/who-would-build-a-kernel-in-java/pull/247) | Add insertion-ordered LinkedHashMap | Merged |
| [JackFurton/who-would-build-a-kernel-in-java](https://github.com/JackFurton/who-would-build-a-kernel-in-java) | [#261](https://github.com/JackFurton/who-would-build-a-kernel-in-java/pull/261) | Math: Add nextUp, nextDown, nextAfter, ulp and scalb | Merged |
| [JackFurton/who-would-build-a-kernel-in-java](https://github.com/JackFurton/who-would-build-a-kernel-in-java) | [#289](https://github.com/JackFurton/who-would-build-a-kernel-in-java/pull/289) | fix: preserve quoted pipe arguments in shell | Merged |
| [JackFurton/who-would-build-a-kernel-in-java](https://github.com/JackFurton/who-would-build-a-kernel-in-java) | [#305](https://github.com/JackFurton/who-would-build-a-kernel-in-java/pull/305) | feat(kernel): support musl startup system calls | Merged |
| [JackFurton/who-would-build-a-kernel-in-java](https://github.com/JackFurton/who-would-build-a-kernel-in-java) | [#329](https://github.com/JackFurton/who-would-build-a-kernel-in-java/pull/329) | test: cover ArrayDeque removeLast edge cases | Merged |
| [JackFurton/who-would-build-a-kernel-in-java](https://github.com/JackFurton/who-would-build-a-kernel-in-java) | [#335](https://github.com/JackFurton/who-would-build-a-kernel-in-java/pull/335) | Support configurable ping counts | Merged |
| [JackFurton/who-would-build-a-kernel-in-java](https://github.com/JackFurton/who-would-build-a-kernel-in-java) | [#378](https://github.com/JackFurton/who-would-build-a-kernel-in-java/pull/378) | feat(shell): add touch command | Merged |
| [jaikaran109/51_Web_Projects](https://github.com/jaikaran109/51_Web_Projects) | [#169](https://github.com/jaikaran109/51_Web_Projects/pull/169) | Fix: add playable shapes game and correct layout | Merged |
| [jaikaran109/51_Web_Projects](https://github.com/jaikaran109/51_Web_Projects) | [#253](https://github.com/jaikaran109/51_Web_Projects/pull/253) | perf: optimize raster images and lazy-load page media | Merged |
| [jaikaran109/51_Web_Projects](https://github.com/jaikaran109/51_Web_Projects) | [#254](https://github.com/jaikaran109/51_Web_Projects/pull/254) | fix: add SEO metadata and SVG favicons to project pages | Merged |
| [jaikaran109/51_Web_Projects](https://github.com/jaikaran109/51_Web_Projects) | [#277](https://github.com/jaikaran109/51_Web_Projects/pull/277) | Fix: enable alarm audio after user interaction | Merged |
| [JamshidS/aiset](https://github.com/JamshidS/aiset) | [#74](https://github.com/JamshidS/aiset/pull/74) | test: cover transcript state transitions | Merged |
| [JamshidS/aiset](https://github.com/JamshidS/aiset) | [#104](https://github.com/JamshidS/aiset/pull/104) | Feat/teammap outline | Merged |
| [JamshidS/aiset](https://github.com/JamshidS/aiset) | [#105](https://github.com/JamshidS/aiset/pull/105) | feat: add teammap run command | Merged |
| [JExcellence/JEHibernate](https://github.com/JExcellence/JEHibernate) | [#11](https://github.com/JExcellence/JEHibernate/pull/11) | Add project style EditorConfig | Merged |
| [jzheaux/reader](https://github.com/jzheaux/reader) | [#212](https://github.com/jzheaux/reader/pull/212) | Refresh open deck overview when slides or theme change | Merged |
| [KHolodilin/spring-transactional-outbox-kafka](https://github.com/KHolodilin/spring-transactional-outbox-kafka) | [#81](https://github.com/KHolodilin/spring-transactional-outbox-kafka/pull/81) | Fix VT observability and naming | Merged |
| [knnmelprop/YAADO](https://github.com/knnmelprop/YAADO) | [#124](https://github.com/knnmelprop/YAADO/pull/124) | test(ackeret-polar): add hand-checked reference cases | Merged |
| [knnmelprop/YAADO](https://github.com/knnmelprop/YAADO) | [#125](https://github.com/knnmelprop/YAADO/pull/125) | Fix/102 openvsp script builder tests | Merged |
| [knnmelprop/YAADO](https://github.com/knnmelprop/YAADO) | [#126](https://github.com/knnmelprop/YAADO/pull/126) | fix: [launch-angle-sweep] replace result dictionaries with typed cont… | Merged |
| [komallsingh/api-contract-guardian](https://github.com/komallsingh/api-contract-guardian) | [#23](https://github.com/komallsingh/api-contract-guardian/pull/23) | docs: add API troubleshooting guidance | Merged |
| [komallsingh/api-contract-guardian](https://github.com/komallsingh/api-contract-guardian) | [#24](https://github.com/komallsingh/api-contract-guardian/pull/24) | test: assert contracts for multiple router mounts | Merged |
| [komallsingh/api-contract-guardian](https://github.com/komallsingh/api-contract-guardian) | [#25](https://github.com/komallsingh/api-contract-guardian/pull/25) | test: cover nested cross-file route discovery | Merged |
| [komallsingh/api-contract-guardian](https://github.com/komallsingh/api-contract-guardian) | [#29](https://github.com/komallsingh/api-contract-guardian/pull/29) | CI: split lint, test, and build jobs | Merged |
| [komallsingh/api-contract-guardian](https://github.com/komallsingh/api-contract-guardian) | [#31](https://github.com/komallsingh/api-contract-guardian/pull/31) | docs: explain cross-file Express router composition | Merged |
| [Krrishkumar125/create-bullmq-app](https://github.com/Krrishkumar125/create-bullmq-app) | [#6](https://github.com/Krrishkumar125/create-bullmq-app/pull/6) | fix(redis): rate-limit connection error logs | Merged |
| [Krrishkumar125/zod-india](https://github.com/Krrishkumar125/zod-india) | [#5](https://github.com/Krrishkumar125/zod-india/pull/5) | feat: add Udyam registration validator | Merged |
| [Krrishkumar125/zod-india](https://github.com/Krrishkumar125/zod-india) | [#6](https://github.com/Krrishkumar125/zod-india/pull/6) | feat: add CIN validator | Merged |
| [kubernetes-sigs/agent-sandbox](https://github.com/kubernetes-sigs/agent-sandbox) | [#2618](https://github.com/kubernetes-sigs/agent-sandbox/pull/2618) | examples: fix analytics notebook command upload status | Merged |
| [kylemichaelreaves/budget-visualizer-app](https://github.com/kylemichaelreaves/budget-visualizer-app) | [#156](https://github.com/kylemichaelreaves/budget-visualizer-app/pull/156) | fix(a11y): wire accessible names and descriptions | Merged |
| [laaielichter/Ai-edit-studio](https://github.com/laaielichter/Ai-edit-studio) | [#33](https://github.com/laaielichter/Ai-edit-studio/pull/33) | feat: export timeline captions as SRT and VTT | Merged |
| [laaielichter/Ai-edit-studio](https://github.com/laaielichter/Ai-edit-studio) | [#34](https://github.com/laaielichter/Ai-edit-studio/pull/34) | docs: sync tool counts and version labels | Merged |
| [laaielichter/Ai-edit-studio](https://github.com/laaielichter/Ai-edit-studio) | [#37](https://github.com/laaielichter/Ai-edit-studio/pull/37) | docs: add troubleshooting guidance for common errors | Merged |
| [laaielichter/Ai-edit-studio](https://github.com/laaielichter/Ai-edit-studio) | [#164](https://github.com/laaielichter/Ai-edit-studio/pull/164) | docs: keep studio_edit operation guide in sync | Merged |
| [laaielichter/Godotwright](https://github.com/laaielichter/Godotwright) | [#155](https://github.com/laaielichter/Godotwright/pull/155) | feat(ci): emit GitHub workflow annotations | Merged |
| [laaielichter/Godotwright](https://github.com/laaielichter/Godotwright) | [#234](https://github.com/laaielichter/Godotwright/pull/234) | feat: add park bench recipe | Merged |
| [laaielichter/Stashpad](https://github.com/laaielichter/Stashpad) | [#108](https://github.com/laaielichter/Stashpad/pull/108) | Add OpenCode MCP setup support | Merged |
| [laaielichter/Stashpad](https://github.com/laaielichter/Stashpad) | [#109](https://github.com/laaielichter/Stashpad/pull/109) | Translate review UI into English | Merged |
| [lachydotmcg/capri-desktop](https://github.com/lachydotmcg/capri-desktop) | [#209](https://github.com/lachydotmcg/capri-desktop/pull/209) | fix: fade mod status messages after a delay | Merged |
| [lachydotmcg/capri-desktop](https://github.com/lachydotmcg/capri-desktop) | [#270](https://github.com/lachydotmcg/capri-desktop/pull/270) | Add a Minecraft starter skill | Merged |
| [lacs-project/sysknife](https://github.com/lacs-project/sysknife) | [#813](https://github.com/lacs-project/sysknife/pull/813) | fix(ci): harden test reachability detection | Merged |
| [Larson-Logan/medal-sync](https://github.com/Larson-Logan/medal-sync) | [#114](https://github.com/Larson-Logan/medal-sync/pull/114) | fix(cli): align help command categories | Merged |
| [LennardGeissler/blindbucket](https://github.com/LennardGeissler/blindbucket) | [#14](https://github.com/LennardGeissler/blindbucket/pull/14) | feat(cli): add JSON output to keys list | Merged |
| [LennardGeissler/blindbucket](https://github.com/LennardGeissler/blindbucket) | [#192](https://github.com/LennardGeissler/blindbucket/pull/192) | feat(cli): report Go build metadata in version output | Merged |
| [Lennonhaha/fibemate-react-native](https://github.com/Lennonhaha/fibemate-react-native) | [#71](https://github.com/Lennonhaha/fibemate-react-native/pull/71) | Fix/67 jest no tests gate | Merged |
| [leo-aa88/PetitePass](https://github.com/leo-aa88/PetitePass) | [#73](https://github.com/leo-aa88/PetitePass/pull/73) | ci: pin actions and attest release artifacts | Merged |
| [lingdojo/kana-dojo](https://github.com/lingdojo/kana-dojo) | [#29804](https://github.com/lingdojo/kana-dojo/pull/29804) | content: add new japanese false friend #36 | Merged |
| [livesport/homer](https://github.com/livesport/homer) | [#79](https://github.com/livesport/homer/pull/79) | test(console): cover download utilities (#51) | Merged |
| [Louayzouaoui1/claude-hud](https://github.com/Louayzouaoui1/claude-hud) | [#8](https://github.com/Louayzouaoui1/claude-hud/pull/8) | test: cover token counting and cache pricing (#7) | Merged |
| [mahanmntz/pa-varaq](https://github.com/mahanmntz/pa-varaq) | [#32](https://github.com/mahanmntz/pa-varaq/pull/32) | feat(api): redact personal data from logs | Merged |
| [mahanmntz/pa-varaq](https://github.com/mahanmntz/pa-varaq) | [#34](https://github.com/mahanmntz/pa-varaq/pull/34) | test(shared): cover validator edge cases (#22) | Merged |
| [mahanmntz/pa-varaq](https://github.com/mahanmntz/pa-varaq) | [#35](https://github.com/mahanmntz/pa-varaq/pull/35) | chore(infra): harden containers and add health checks (#17) | Merged |
| [MAKHMUDuz/melyar](https://github.com/MAKHMUDuz/melyar) | [#16](https://github.com/MAKHMUDuz/melyar/pull/16) | test(innertube): cover parser response fixtures | Merged |
| [MAKHMUDuz/melyar](https://github.com/MAKHMUDuz/melyar) | [#51](https://github.com/MAKHMUDuz/melyar/pull/51) | fix(core): discover yt-dlp across platforms | Merged |
| [MAKHMUDuz/melyar](https://github.com/MAKHMUDuz/melyar) | [#52](https://github.com/MAKHMUDuz/melyar/pull/52) | perf(core): isolate CXX bridge compilation | Merged |
| [malav2110/explain-diff-html](https://github.com/malav2110/explain-diff-html) | [#32](https://github.com/malav2110/explain-diff-html/pull/32) | fix: name verification artifacts and omit attribution claims | Merged |
| [malav2110/explain-diff-html](https://github.com/malav2110/explain-diff-html) | [#45](https://github.com/malav2110/explain-diff-html/pull/45) | fix: detect raw end tags and comments inside code blocks | Merged |
| [malav2110/explain-diff-html](https://github.com/malav2110/explain-diff-html) | [#54](https://github.com/malav2110/explain-diff-html/pull/54) | fix: validate code-block range labels | Merged |
| [Manny-Minecraft/CreateMobGrinding](https://github.com/Manny-Minecraft/CreateMobGrinding) | [#13](https://github.com/Manny-Minecraft/CreateMobGrinding/pull/13) | compat: add Guard Villagers entity to tier 3 | Merged |
| [marcovisona/arca](https://github.com/marcovisona/arca) | [#6](https://github.com/marcovisona/arca/pull/6) | test: cover Unicode ZIP filenames | Merged |
| [marstr/baronial](https://github.com/marstr/baronial) | [#133](https://github.com/marstr/baronial/pull/133) | Check for Perl before building on Windows | Merged |
| [marstr/baronial](https://github.com/marstr/baronial) | [#134](https://github.com/marstr/baronial/pull/134) | Handle diff against an empty repository | Merged |
| [McanKul/offpdf](https://github.com/McanKul/offpdf) | [#113](https://github.com/McanKul/offpdf/pull/113) | Preserve Open With intake order with desktop regression coverage | Merged |
| [McanKul/offpdf](https://github.com/McanKul/offpdf) | [#148](https://github.com/McanKul/offpdf/pull/148) | feat(ocr): remember selected OCR languages | Merged |
| [MeshLive/meshlive-android](https://github.com/MeshLive/meshlive-android) | [#11](https://github.com/MeshLive/meshlive-android/pull/11) | docs: clarify release verification and terms | Merged |
| [michaelegner/architecture-intelligence-platform](https://github.com/michaelegner/architecture-intelligence-platform) | [#602](https://github.com/michaelegner/architecture-intelligence-platform/pull/602) | test: cover ClaimEffectSet.is_empty | Merged |
| [michaelegner/architecture-intelligence-platform](https://github.com/michaelegner/architecture-intelligence-platform) | [#603](https://github.com/michaelegner/architecture-intelligence-platform/pull/603) | test: cover utf8 helper encoding behavior | Merged |
| [midtownrobotics/Gearbox](https://github.com/midtownrobotics/Gearbox) | [#364](https://github.com/midtownrobotics/Gearbox/pull/364) | fix(inventory): edit quantities from Locations | Merged |
| [MilkteaTW1/piscout](https://github.com/MilkteaTW1/piscout) | [#12](https://github.com/MilkteaTW1/piscout/pull/12) | i18n: add Hindi locale | Merged |
| [MilkteaTW1/piscout](https://github.com/MilkteaTW1/piscout) | [#13](https://github.com/MilkteaTW1/piscout/pull/13) | Add Urdu locale (#11) | Merged |
| [MilkteaTW1/piscout](https://github.com/MilkteaTW1/piscout) | [#14](https://github.com/MilkteaTW1/piscout/pull/14) | Add Arabic locale (#11) | Merged |
| [MilkteaTW1/piscout](https://github.com/MilkteaTW1/piscout) | [#17](https://github.com/MilkteaTW1/piscout/pull/17) | Add Spanish locale | Merged |
| [modrollstudio/Modroll-Studio-Website](https://github.com/modrollstudio/Modroll-Studio-Website) | [#110](https://github.com/modrollstudio/Modroll-Studio-Website/pull/110) | feat(navbar): add interactive d20 logo roll | Merged |
| [moizycodes/moizy-open-source-issues](https://github.com/moizycodes/moizy-open-source-issues) | [#229](https://github.com/moizycodes/moizy-open-source-issues/pull/229) | feat: add debounceAsync utility | Merged |
| [moizycodes/moizy-open-source-issues](https://github.com/moizycodes/moizy-open-source-issues) | [#230](https://github.com/moizycodes/moizy-open-source-issues/pull/230) | feat: add date range validation utility | Merged |
| [moizycodes/moizy-open-source-issues](https://github.com/moizycodes/moizy-open-source-issues) | [#231](https://github.com/moizycodes/moizy-open-source-issues/pull/231) | feat: add unsaved changes guard | Merged |
| [moizycodes/moizy-open-source-issues](https://github.com/moizycodes/moizy-open-source-issues) | [#236](https://github.com/moizycodes/moizy-open-source-issues/pull/236) | feat: add form submission state manager | Merged |
| [moizycodes/moizy-open-source-issues](https://github.com/moizycodes/moizy-open-source-issues) | [#237](https://github.com/moizycodes/moizy-open-source-issues/pull/237) | feat: add API date-time format validator | Merged |
| [moizycodes/moizy-open-source-issues](https://github.com/moizycodes/moizy-open-source-issues) | [#244](https://github.com/moizycodes/moizy-open-source-issues/pull/244) | Add trusted redirect URL validation | Merged |
| [moizycodes/moizy-open-source-issues](https://github.com/moizycodes/moizy-open-source-issues) | [#245](https://github.com/moizycodes/moizy-open-source-issues/pull/245) | Add secure request ID generation | Merged |
| [Mr-Dark-debug/Moonfold](https://github.com/Mr-Dark-debug/Moonfold) | [#17](https://github.com/Mr-Dark-debug/Moonfold/pull/17) | Map OpenCode usage-limit errors to handoff | Merged |
| [mrsarthi/Chorrent](https://github.com/mrsarthi/Chorrent) | [#9](https://github.com/mrsarthi/Chorrent/pull/9) | feat: add shell completion generation | Merged |
| [mrsarthi/Chorrent](https://github.com/mrsarthi/Chorrent) | [#10](https://github.com/mrsarthi/Chorrent/pull/10) | Add machine-readable JSON CLI output | Merged |
| [MustacheCase/zanadir](https://github.com/MustacheCase/zanadir) | [#736](https://github.com/MustacheCase/zanadir/pull/736) | feat: recognise Import Linter as a Python linter | Merged |
| [Muvon/octoweb](https://github.com/Muvon/octoweb) | [#25](https://github.com/Muvon/octoweb/pull/25) | Fix host:port address bar navigation | Merged |
| [nahaktarun/godevtool](https://github.com/nahaktarun/godevtool) | [#59](https://github.com/nahaktarun/godevtool/pull/59) | feat: expose godevtool version in dashboard and exports | Merged |
| [Nauro-AI/nauro](https://github.com/Nauro-AI/nauro) | [#757](https://github.com/Nauro-AI/nauro/pull/757) | fix(cli): validate --add-repo paths before initialization | Merged |
| [necoz-oss/is-kit](https://github.com/necoz-oss/is-kit) | [#385](https://github.com/necoz-oss/is-kit/pull/385) | test: verify oneOf evaluation order and short-circuiting | Merged |
| [netweir/netweir](https://github.com/netweir/netweir) | [#163](https://github.com/netweir/netweir/pull/163) | fix(records): limit row selectors to read rows | Merged |
| [ngpdf/ngpdf](https://github.com/ngpdf/ngpdf) | [#111](https://github.com/ngpdf/ngpdf/pull/111) | feat(core): complete document metadata | Merged |
| [nicanor-korir/kenya-regions](https://github.com/nicanor-korir/kenya-regions) | [#44](https://github.com/nicanor-korir/kenya-regions/pull/44) | Add TypeScript checks for documentation examples | Merged |
| [nikhilb2/simple-invoicing-free-gst-billing-software](https://github.com/nikhilb2/simple-invoicing-free-gst-billing-software) | [#595](https://github.com/nikhilb2/simple-invoicing-free-gst-billing-software/pull/595) | fix(a11y): label company and marketplace fields | Merged |
| [nikhilb2/simple-invoicing-free-gst-billing-software](https://github.com/nikhilb2/simple-invoicing-free-gst-billing-software) | [#596](https://github.com/nikhilb2/simple-invoicing-free-gst-billing-software/pull/596) | fix(backend): validate invoice item tax overrides | Merged |
| [nikhilb2/simple-invoicing-free-gst-billing-software](https://github.com/nikhilb2/simple-invoicing-free-gst-billing-software) | [#624](https://github.com/nikhilb2/simple-invoicing-free-gst-billing-software/pull/624) | fix: exclude purchase invoices from GSTR-1 validation | Merged |
| [nikhilb2/simple-invoicing-free-gst-billing-software](https://github.com/nikhilb2/simple-invoicing-free-gst-billing-software) | [#771](https://github.com/nikhilb2/simple-invoicing-free-gst-billing-software/pull/771) | feat: add effective-dated TDS/TCS foundation | Merged |
| [nikhilb2/simple-invoicing-free-gst-billing-software](https://github.com/nikhilb2/simple-invoicing-free-gst-billing-software) | [#954](https://github.com/nikhilb2/simple-invoicing-free-gst-billing-software/pull/954) | ci: add nightly Playwright end-to-end workflow | Merged |
| [NimbleBrainInc/nimblebrain](https://github.com/NimbleBrainInc/nimblebrain) | [#2223](https://github.com/NimbleBrainInc/nimblebrain/pull/2223) | fix(web): make locked skill toggle announcements tier-aware | Merged |
| [nishal21/NekoDroid](https://github.com/nishal21/NekoDroid) | [#7](https://github.com/nishal21/NekoDroid/pull/7) | test: cover APK package-name helpers | Merged |
| [nitturkaryash/open-bpo](https://github.com/nitturkaryash/open-bpo) | [#14](https://github.com/nitturkaryash/open-bpo/pull/14) | feat(console): show session elapsed duration | Merged |
| [nitturkaryash/open-bpo](https://github.com/nitturkaryash/open-bpo) | [#18](https://github.com/nitturkaryash/open-bpo/pull/18) | Validate recipe IDs in demo call requests | Merged |
| [nitturkaryash/open-bpo](https://github.com/nitturkaryash/open-bpo) | [#19](https://github.com/nitturkaryash/open-bpo/pull/19) | Improve demo shutdown logging | Merged |
| [nooriegarg/ContribIQ](https://github.com/nooriegarg/ContribIQ) | [#59](https://github.com/nooriegarg/ContribIQ/pull/59) | fix: Handle unavailable password reset requests correctly | Merged |
| [nooriegarg/ContribIQ](https://github.com/nooriegarg/ContribIQ) | [#81](https://github.com/nooriegarg/ContribIQ/pull/81) | fix: handle inaccessible GitHub repositories gracefully | Merged |
| [noruzzamans/gslider-blocks](https://github.com/noruzzamans/gslider-blocks) | [#389](https://github.com/noruzzamans/gslider-blocks/pull/389) | fix(mcp): stop fabricating media attachment IDs | Merged |
| [nrzz/claude-code-notify](https://github.com/nrzz/claude-code-notify) | [#4](https://github.com/nrzz/claude-code-notify/pull/4) | Add Pushover notification channel | Merged |
| [nrzz/claude-cost-guard](https://github.com/nrzz/claude-cost-guard) | [#14](https://github.com/nrzz/claude-cost-guard/pull/14) | feat: add budget check command | Merged |
| [NycolazSec/tcpcat](https://github.com/NycolazSec/tcpcat) | [#161](https://github.com/NycolazSec/tcpcat/pull/161) | docs: document scan exit status | Merged |
| [oasamz09-ctrl/standup-digest](https://github.com/oasamz09-ctrl/standup-digest) | [#4](https://github.com/oasamz09-ctrl/standup-digest/pull/4) | Add ready-made question templates | Merged |
| [oasamz09-ctrl/standup-digest](https://github.com/oasamz09-ctrl/standup-digest) | [#6](https://github.com/oasamz09-ctrl/standup-digest/pull/6) | docs: clarify Google Forms quick start | Merged |
| [olo-labs/olo](https://github.com/olo-labs/olo) | [#200](https://github.com/olo-labs/olo/pull/200) | Docs/json validate examples | Merged |
| [olo-labs/olo](https://github.com/olo-labs/olo) | [#276](https://github.com/olo-labs/olo/pull/276) | docs: add automated Markdown link validation | Merged |
| [omarelshamy25x/shamy-arabic-nlp](https://github.com/omarelshamy25x/shamy-arabic-nlp) | [#460](https://github.com/omarelshamy25x/shamy-arabic-nlp/pull/460) | Fix is_arabizi detection for Arabic presentation forms | Merged |
| [Open-Glassbeetle/glassbeetle](https://github.com/Open-Glassbeetle/glassbeetle) | [#372](https://github.com/Open-Glassbeetle/glassbeetle/pull/372) | ci: compile Rust desktop shell in CI | Merged |
| [open-telemetry/opentelemetry-kotlin](https://github.com/open-telemetry/opentelemetry-kotlin) | [#1316](https://github.com/open-telemetry/opentelemetry-kotlin/pull/1316) | fix(logging): isolate failures during log emission | Merged |
| [openapi/contributors](https://github.com/openapi/contributors) | [#4](https://github.com/openapi/contributors/pull/4) | docs: add Aaqibhafeez Khan to contributors | Merged |
| [openapi/gknowledge](https://github.com/openapi/gknowledge) | [#30](https://github.com/openapi/gknowledge/pull/30) | fix: support source re-ingestion and removal | Merged |
| [openapi/gknowledge](https://github.com/openapi/gknowledge) | [#31](https://github.com/openapi/gknowledge/pull/31) | fix: verify Flatpak bundles during release | Merged |
| [openapi/gknowledge](https://github.com/openapi/gknowledge) | [#55](https://github.com/openapi/gknowledge/pull/55) | feat(ui): split review queue by item type | Merged |
| [openslop/openslop](https://github.com/openslop/openslop) | [#1401](https://github.com/openslop/openslop/pull/1401) | fix: scope edit script attrs to element types | Merged |
| [openvibely/openvibely](https://github.com/openvibely/openvibely) | [#1709](https://github.com/openvibely/openvibely/pull/1709) | Avoid copying recording events on capture timer ticks | Merged |
| [openvibely/openvibely](https://github.com/openvibely/openvibely) | [#1830](https://github.com/openvibely/openvibely/pull/1830) | Precompute card cursor sort keys once per row | Merged |
| [OpenWave-India/modeldiff](https://github.com/OpenWave-India/modeldiff) | [#47](https://github.com/OpenWave-India/modeldiff/pull/47) | feat(cli): add offline starter suite initializer | Merged |
| [Orbit-xyz/orbit-docs](https://github.com/Orbit-xyz/orbit-docs) | [#22](https://github.com/Orbit-xyz/orbit-docs/pull/22) | docs: add TypeScript SDK contract examples | Merged |
| [Orbit-xyz/orbit-docs](https://github.com/Orbit-xyz/orbit-docs) | [#28](https://github.com/Orbit-xyz/orbit-docs/pull/28) | docs: add contributor guidance, MIT license and edit links | Merged |
| [Orbit-xyz/orbit-docs](https://github.com/Orbit-xyz/orbit-docs) | [#29](https://github.com/Orbit-xyz/orbit-docs/pull/29) | feat: add sitemap, robots and custom 404 page | Merged |
| [oscarbol09/jvm-mcp](https://github.com/oscarbol09/jvm-mcp) | [#97](https://github.com/oscarbol09/jvm-mcp/pull/97) | Fix/75 actuator default health | Merged |
| [oscarbol09/jvm-mcp](https://github.com/oscarbol09/jvm-mcp) | [#181](https://github.com/oscarbol09/jvm-mcp/pull/181) | feat(cli): add JSON output to list, memory, and threads | Merged |
| [osrep/Runes2P.jl](https://github.com/osrep/Runes2P.jl) | [#117](https://github.com/osrep/Runes2P.jl/pull/117) | docs: refer to the first radial face (#22) | Merged |
| [pacocartones/free-llm-api-hub](https://github.com/pacocartones/free-llm-api-hub) | [#389](https://github.com/pacocartones/free-llm-api-hub/pull/389) | data(vercel-ai-gateway): record prompt retention policy | Merged |
| [pacocartones/free-llm-api-hub](https://github.com/pacocartones/free-llm-api-hub) | [#391](https://github.com/pacocartones/free-llm-api-hub/pull/391) | data(rev-ai): clarify free-credit commercial terms | Merged |
| [pacocartones/free-llm-api-hub](https://github.com/pacocartones/free-llm-api-hub) | [#505](https://github.com/pacocartones/free-llm-api-hub/pull/505) | docs: remove stale roadmap and backlog claims | Merged |
| [pacocartones/free-llm-api-hub](https://github.com/pacocartones/free-llm-api-hub) | [#637](https://github.com/pacocartones/free-llm-api-hub/pull/637) | test: cover API key host pinning in validator | Merged |
| [PatrickAttankurugu/AfricaPEP](https://github.com/PatrickAttankurugu/AfricaPEP) | [#79](https://github.com/PatrickAttankurugu/AfricaPEP/pull/79) | test: cover Wikidata party affiliation extraction | Merged |
| [PatrickAttankurugu/AfricaPEP](https://github.com/PatrickAttankurugu/AfricaPEP) | [#80](https://github.com/PatrickAttankurugu/AfricaPEP/pull/80) | Feat/arabic name transliteration | Merged |
| [perfectmodelslab/ComfyUI-PerfectLab](https://github.com/perfectmodelslab/ComfyUI-PerfectLab) | [#5](https://github.com/perfectmodelslab/ComfyUI-PerfectLab/pull/5) | feat: add fashion decade wildcard pack | Merged |
| [petertzy/deeplocal-chat-adapter](https://github.com/petertzy/deeplocal-chat-adapter) | [#88](https://github.com/petertzy/deeplocal-chat-adapter/pull/88) | feat: discover project verification commands | Merged |
| [petertzy/markdown-reader](https://github.com/petertzy/markdown-reader) | [#463](https://github.com/petertzy/markdown-reader/pull/463) | docs: refresh README and organize user documentation | Merged |
| [PINNeAPPle-Labs/PINNeAPPle](https://github.com/PINNeAPPle-Labs/PINNeAPPle) | [#2328](https://github.com/PINNeAPPle-Labs/PINNeAPPle/pull/2328) | fix(analysis): add boundary observation operator | Merged |
| [Prabodh-dev/fairly](https://github.com/Prabodh-dev/fairly) | [#23](https://github.com/Prabodh-dev/fairly/pull/23) | Add seeded hot-key benchmark distributions | Merged |
| [Pratyush-Panda-2006/CAREERFORGE](https://github.com/Pratyush-Panda-2006/CAREERFORGE) | [#216](https://github.com/Pratyush-Panda-2006/CAREERFORGE/pull/216) | feat(ai-voice-studio): show active voice sample playback | Merged |
| [Pratyush-Panda-2006/CAREERFORGE](https://github.com/Pratyush-Panda-2006/CAREERFORGE) | [#217](https://github.com/Pratyush-Panda-2006/CAREERFORGE/pull/217) | feat(luxury-realms): add curated luxury amenity badges | Merged |
| [Pratyush-Panda-2006/CAREERFORGE](https://github.com/Pratyush-Panda-2006/CAREERFORGE) | [#2452](https://github.com/Pratyush-Panda-2006/CAREERFORGE/pull/2452) | feat(edtech-academy): add course duration and difficulty badges | Merged |
| [Pratyush-Panda-2006/CAREERFORGE](https://github.com/Pratyush-Panda-2006/CAREERFORGE) | [#2453](https://github.com/Pratyush-Panda-2006/CAREERFORGE/pull/2453) | feat(cybersecurity-sentinel): add copy-to-clipboard feedback | Merged |
| [Pratyush-Panda-2006/CAREERFORGE](https://github.com/Pratyush-Panda-2006/CAREERFORGE) | [#3056](https://github.com/Pratyush-Panda-2006/CAREERFORGE/pull/3056) | feat(fitness-crossfit-pro): add ROI and savings forecaster | Merged |
| [pug-sh/pug](https://github.com/pug-sh/pug) | [#197](https://github.com/pug-sh/pug/pull/197) | Fix/190 expired token cleanup | Merged |
| [purahan/ros2_lingua](https://github.com/purahan/ros2_lingua) | [#64](https://github.com/purahan/ros2_lingua/pull/64) | fix(packaging): declare maintainers and runtime/build dependencies | Merged |
| [purahan/ros2_lingua](https://github.com/purahan/ros2_lingua) | [#74](https://github.com/purahan/ros2_lingua/pull/74) | fix: CI/CD improvements—expand linting, fix badge, add backend tests,… | Merged |
| [rafaelsilvabr/pdfHandler](https://github.com/rafaelsilvabr/pdfHandler) | [#23](https://github.com/rafaelsilvabr/pdfHandler/pull/23) | Allow reordering images before creating a PDF | Merged |
| [rakeshnitb23/toolism](https://github.com/rakeshnitb23/toolism) | [#162](https://github.com/rakeshnitb23/toolism/pull/162) | Feat/action mcp timeout | Merged |
| [rakeshnitb23/toolism](https://github.com/rakeshnitb23/toolism) | [#165](https://github.com/rakeshnitb23/toolism/pull/165) | docs: add feature request issue form | Merged |
| [rakeshnitb23/toolism](https://github.com/rakeshnitb23/toolism) | [#190](https://github.com/rakeshnitb23/toolism/pull/190) | test(mcp): cover stderr tail edge cases | Merged |
| [rayl15/OpenVision](https://github.com/rayl15/OpenVision) | [#79](https://github.com/rayl15/OpenVision/pull/79) | Add voice command to start a new conversation | Merged |
| [recodehive/Opensource-practice](https://github.com/recodehive/Opensource-practice) | [#216](https://github.com/recodehive/Opensource-practice/pull/216) | Add aaqibhafeez khan | Merged |
| [RhinoLink-Tech/data-fabric](https://github.com/RhinoLink-Tech/data-fabric) | [#773](https://github.com/RhinoLink-Tech/data-fabric/pull/773) | fix(hudi): validate latest incremental commit count | Merged |
| [RhinoLink-Tech/data-fabric](https://github.com/RhinoLink-Tech/data-fabric) | [#774](https://github.com/RhinoLink-Tech/data-fabric/pull/774) | fix(delta): report vacuum as unsupported | Merged |
| [RizgarOzan/tmp-glyph-audit](https://github.com/RizgarOzan/tmp-glyph-audit) | [#10](https://github.com/RizgarOzan/tmp-glyph-audit/pull/10) | Add JSON audit reports for CI (#4) | Merged |
| [RizgarOzan/tmp-glyph-audit](https://github.com/RizgarOzan/tmp-glyph-audit) | [#11](https://github.com/RizgarOzan/tmp-glyph-audit/pull/11) | Add GitHub Actions glyph annotations (#5) | Merged |
| [RizgarOzan/tmp-glyph-audit](https://github.com/RizgarOzan/tmp-glyph-audit) | [#12](https://github.com/RizgarOzan/tmp-glyph-audit/pull/12) | feat: scan Unity Localization string tables | Merged |
| [RizgarOzan/tmp-glyph-audit](https://github.com/RizgarOzan/tmp-glyph-audit) | [#13](https://github.com/RizgarOzan/tmp-glyph-audit/pull/13) | test: cover AuditReport behavior | Merged |
| [RizgarOzan/tmp-glyph-audit](https://github.com/RizgarOzan/tmp-glyph-audit) | [#14](https://github.com/RizgarOzan/tmp-glyph-audit/pull/14) | feat: allow custom CLI settings file | Merged |
| [Robert-GeorgeDev/ValidRO](https://github.com/Robert-GeorgeDev/ValidRO) | [#17](https://github.com/Robert-GeorgeDev/ValidRO/pull/17) | feat: add Romanian licence plate validation | Merged |
| [Robert-GeorgeDev/ValidRO](https://github.com/Robert-GeorgeDev/ValidRO) | [#18](https://github.com/Robert-GeorgeDev/ValidRO/pull/18) | feat: add Romanian phone number validation | Merged |
| [rohit746/pdf-view.nvim](https://github.com/rohit746/pdf-view.nvim) | [#69](https://github.com/rohit746/pdf-view.nvim/pull/69) | fix: clamp restored viewer positions | Merged |
| [rotorflight/rotorflight-lua-ethos-suite](https://github.com/rotorflight/rotorflight-lua-ethos-suite) | [#2811](https://github.com/rotorflight/rotorflight-lua-ethos-suite/pull/2811) | fix(tune-advisor): bound failed history save retries | Merged |
| [rotorflight/rotorflight-lua-ethos-suite](https://github.com/rotorflight/rotorflight-lua-ethos-suite) | [#2858](https://github.com/rotorflight/rotorflight-lua-ethos-suite/pull/2858) | perf(audio): measure wakeup heap and instruction cost | Merged |
| [rp2839/visio-mcp](https://github.com/rp2839/visio-mcp) | [#97](https://github.com/rp2839/visio-mcp/pull/97) | docs: [A01] Document second-user named-pipe isolation acceptance procedure | Merged |
| [rp2839/visio-mcp](https://github.com/rp2839/visio-mcp) | [#102](https://github.com/rp2839/visio-mcp/pull/102) | docs(a02): add current-build manual acceptance record | Merged |
| [rp2839/visio-mcp](https://github.com/rp2839/visio-mcp) | [#103](https://github.com/rp2839/visio-mcp/pull/103) | docs(a03): add cross-environment acceptance matrix | Merged |
| [saksham10arora-dotcom/everything-claude-codex](https://github.com/saksham10arora-dotcom/everything-claude-codex) | [#45](https://github.com/saksham10arora-dotcom/everything-claude-codex/pull/45) | fix: ask before destructive git clean commands | Merged |
| [saksham10arora-dotcom/everything-claude-codex](https://github.com/saksham10arora-dotcom/everything-claude-codex) | [#88](https://github.com/saksham10arora-dotcom/everything-claude-codex/pull/88) | docs: add Linux and WSL setup guide | Merged |
| [scs0209/claude-locator](https://github.com/scs0209/claude-locator) | [#8](https://github.com/scs0209/claude-locator/pull/8) | Feat/issue 2 svelte 4 example | Merged |
| [sdageltc/agent-durability-bench](https://github.com/sdageltc/agent-durability-bench) | [#8](https://github.com/sdageltc/agent-durability-bench/pull/8) | feat: add AutoGen AgentChat v0.4 adapter (#4) | Merged |
| [sdageltc/letitloop](https://github.com/sdageltc/letitloop) | [#113](https://github.com/sdageltc/letitloop/pull/113) | feat: add interactive WAL crash recovery visualizer (#90) | Merged |
| [sdlc-pro/spring-lens](https://github.com/sdlc-pro/spring-lens) | [#535](https://github.com/sdlc-pro/spring-lens/pull/535) | Add transaction propagation behavior enum | Merged |
| [sdlc-pro/spring-lens](https://github.com/sdlc-pro/spring-lens) | [#682](https://github.com/sdlc-pro/spring-lens/pull/682) | feat(core): add transaction event type enum | Merged |
| [seep-labs/cablegram-server](https://github.com/seep-labs/cablegram-server) | [#12](https://github.com/seep-labs/cablegram-server/pull/12) | test: cover profile PIN and lock switch routes | Merged |
| [seep-labs/cablegram-server](https://github.com/seep-labs/cablegram-server) | [#13](https://github.com/seep-labs/cablegram-server/pull/13) | test: cover TV pairing PIN flows | Merged |
| [Sekelenao/Flinkboot](https://github.com/Sekelenao/Flinkboot) | [#143](https://github.com/Sekelenao/Flinkboot/pull/143) | Enforce the non-null `StartupEnvironment.get(String)` contract with regression coverage | Merged |
| [Sekelenao/Flinkboot](https://github.com/Sekelenao/Flinkboot) | [#144](https://github.com/Sekelenao/Flinkboot/pull/144) | Enforce execution parallelism versus max-parallelism validation with regression tests | Merged |
| [Sekelenao/Flinkboot](https://github.com/Sekelenao/Flinkboot) | [#285](https://github.com/Sekelenao/Flinkboot/pull/285) | refactor(kafka): remove dead JUnit opens directive | Merged |
| [Sekelenao/Flinkboot](https://github.com/Sekelenao/Flinkboot) | [#286](https://github.com/Sekelenao/Flinkboot/pull/286) | refactor(kafka): store delivery guarantees in enum field | Merged |
| [Sekelenao/Flinkboot](https://github.com/Sekelenao/Flinkboot) | [#287](https://github.com/Sekelenao/Flinkboot/pull/287) | refactor(savepoint): remove legacy restore mode | Merged |
| [Sekelenao/Flinkboot](https://github.com/Sekelenao/Flinkboot) | [#293](https://github.com/Sekelenao/Flinkboot/pull/293) | feat(savepoint): configure default savepoints directory | Merged |
| [Sekelenao/Flinkboot](https://github.com/Sekelenao/Flinkboot) | [#294](https://github.com/Sekelenao/Flinkboot/pull/294) | feat(fluss): add sink builder customizer overload | Merged |
| [Sekelenao/Flinkboot](https://github.com/Sekelenao/Flinkboot) | [#295](https://github.com/Sekelenao/Flinkboot/pull/295) | feat(fluss): add source builder customizer overload | Merged |
| [Sekelenao/Flinkboot](https://github.com/Sekelenao/Flinkboot) | [#296](https://github.com/Sekelenao/Flinkboot/pull/296) | feat(kafka): add source client ID prefix | Merged |
| [semlith/semlith](https://github.com/semlith/semlith) | [#377](https://github.com/semlith/semlith/pull/377) | test: cover client configuration unregistration | Merged |
| [shrihari7396/SentientGate--AI-Powered-Runtime-Security-for-Cloud-Native-Microservices](https://github.com/shrihari7396/SentientGate--AI-Powered-Runtime-Security-for-Cloud-Native-Microservices) | [#50](https://github.com/shrihari7396/SentientGate--AI-Powered-Runtime-Security-for-Cloud-Native-Microservices/pull/50) | ci: lint and typecheck frontend in PR validation | Merged |
| [shrihari7396/SentientGate--AI-Powered-Runtime-Security-for-Cloud-Native-Microservices](https://github.com/shrihari7396/SentientGate--AI-Powered-Runtime-Security-for-Cloud-Native-Microservices) | [#52](https://github.com/shrihari7396/SentientGate--AI-Powered-Runtime-Security-for-Cloud-Native-Microservices/pull/52) | fix: parse structured Ollama anomaly scores | Merged |
| [shrihari7396/SentientGate--AI-Powered-Runtime-Security-for-Cloud-Native-Microservices](https://github.com/shrihari7396/SentientGate--AI-Powered-Runtime-Security-for-Cloud-Native-Microservices) | [#53](https://github.com/shrihari7396/SentientGate--AI-Powered-Runtime-Security-for-Cloud-Native-Microservices/pull/53) | docs: add community issue and pull request templates | Merged |
| [shrihari7396/SentientGate--AI-Powered-Runtime-Security-for-Cloud-Native-Microservices](https://github.com/shrihari7396/SentientGate--AI-Powered-Runtime-Security-for-Cloud-Native-Microservices) | [#62](https://github.com/shrihari7396/SentientGate--AI-Powered-Runtime-Security-for-Cloud-Native-Microservices/pull/62) | Fix misspelled strategies package | Merged |
| [shrihari7396/SentientGate--AI-Powered-Runtime-Security-for-Cloud-Native-Microservices](https://github.com/shrihari7396/SentientGate--AI-Powered-Runtime-Security-for-Cloud-Native-Microservices) | [#63](https://github.com/shrihari7396/SentientGate--AI-Powered-Runtime-Security-for-Cloud-Native-Microservices/pull/63) | Add manual blacklist and block visitor modal | Merged |
| [sid-lakhani/erml](https://github.com/sid-lakhani/erml) | [#13](https://github.com/sid-lakhani/erml/pull/13) | docs: document edge cases and CPU inference benchmarks | Merged |
| [SikamikanikoBG/patzer](https://github.com/SikamikanikoBG/patzer) | [#143](https://github.com/SikamikanikoBG/patzer/pull/143) | feat(review): choose Chess.com import history limit | Merged |
| [SikamikanikoBG/patzer](https://github.com/SikamikanikoBG/patzer) | [#144](https://github.com/SikamikanikoBG/patzer/pull/144) | feat(review): import games from pasted or uploaded PGN | Merged |
| [SikamikanikoBG/patzer](https://github.com/SikamikanikoBG/patzer) | [#147](https://github.com/SikamikanikoBG/patzer/pull/147) | Add Game Review list filters | Merged |
| [skdas20/SkeoTrace](https://github.com/skdas20/SkeoTrace) | [#7](https://github.com/skdas20/SkeoTrace/pull/7) | test: cover ledger hash chain and Merkle integrity | Merged |
| [skdas20/SkeoTrace](https://github.com/skdas20/SkeoTrace) | [#8](https://github.com/skdas20/SkeoTrace/pull/8) | Add Hindi translations to public trace page | Merged |
| [snowops-oss/snowopslabs](https://github.com/snowops-oss/snowopslabs) | [#295](https://github.com/snowops-oss/snowopslabs/pull/295) | test(store): cover cross-version schema migration | Merged |
| [snowops-oss/snowopslabs](https://github.com/snowops-oss/snowopslabs) | [#302](https://github.com/snowops-oss/snowopslabs/pull/302) | fix(cli): preflight Docker VM inotify limit | Merged |
| [SpiliosDimakopoulos/fintwin](https://github.com/SpiliosDimakopoulos/fintwin) | [#48](https://github.com/SpiliosDimakopoulos/fintwin/pull/48) | Document public export and universe functions | Merged |
| [SpiliosDimakopoulos/fintwin](https://github.com/SpiliosDimakopoulos/fintwin) | [#49](https://github.com/SpiliosDimakopoulos/fintwin/pull/49) | Fix accessible names for scenario and forecast charts | Merged |
| [stlynnxx/EclecticElectronics](https://github.com/stlynnxx/EclecticElectronics) | [#26](https://github.com/stlynnxx/EclecticElectronics/pull/26) | Validate uploaded quote images | Merged |
| [stlynnxx/PartsandStock](https://github.com/stlynnxx/PartsandStock) | [#16](https://github.com/stlynnxx/PartsandStock/pull/16) | Improve JSON file formatting with trailing newline | Merged |
| [stlynnxx/PartsandStock](https://github.com/stlynnxx/PartsandStock) | [#42](https://github.com/stlynnxx/PartsandStock/pull/42) | Add tested inventory operations and persistence safeguards | Merged |
| [stlynnxx/PartsandStock](https://github.com/stlynnxx/PartsandStock) | [#43](https://github.com/stlynnxx/PartsandStock/pull/43) | Clean up CLI routing and unused imports | Merged |
| [stlynnxx/Slippery-Penguin](https://github.com/stlynnxx/Slippery-Penguin) | [#9](https://github.com/stlynnxx/Slippery-Penguin/pull/9) | feat: allow bypassing startup update check | Merged |
| [stlynnxx/Slippery-Penguin](https://github.com/stlynnxx/Slippery-Penguin) | [#23](https://github.com/stlynnxx/Slippery-Penguin/pull/23) | fix: clarify empty GTFOBins PDF results | Merged |
| [stlynnxx/Slippery-Penguin](https://github.com/stlynnxx/Slippery-Penguin) | [#24](https://github.com/stlynnxx/Slippery-Penguin/pull/24) | feat: add CSV report generation | Merged |
| [stlynnxx/Slippery-Penguin](https://github.com/stlynnxx/Slippery-Penguin) | [#25](https://github.com/stlynnxx/Slippery-Penguin/pull/25) | docs: add wiki installation guide for issue #10 | Merged |
| [stlynnxx/Slippery-Penguin](https://github.com/stlynnxx/Slippery-Penguin) | [#28](https://github.com/stlynnxx/Slippery-Penguin/pull/28) | test: add core scanner regression coverage | Merged |
| [stlynnxx/Slippery-Penguin](https://github.com/stlynnxx/Slippery-Penguin) | [#37](https://github.com/stlynnxx/Slippery-Penguin/pull/37) | Deduplicate scan findings and retain detection evidence | Merged |
| [StudentSuite/awesome-study-resources](https://github.com/StudentSuite/awesome-study-resources) | [#477](https://github.com/StudentSuite/awesome-study-resources/pull/477) | fix: require HTTPS for study resources (#467) | Merged |
| [StudentSuite/awesome-study-resources](https://github.com/StudentSuite/awesome-study-resources) | [#478](https://github.com/StudentSuite/awesome-study-resources/pull/478) | docs: align PR guidance with contribution workflow (#470) | Merged |
| [TanbirRamim/open-source-radar](https://github.com/TanbirRamim/open-source-radar) | [#283](https://github.com/TanbirRamim/open-source-radar/pull/283) | feat(i18n): add German website locale | Merged |
| [TanbirRamim/open-source-radar](https://github.com/TanbirRamim/open-source-radar) | [#412](https://github.com/TanbirRamim/open-source-radar/pull/412) | feat(languages): add PowerShell quickstart | Merged |
| [Tawjjeh/TalebElm](https://github.com/Tawjjeh/TalebElm) | [#609](https://github.com/Tawjjeh/TalebElm/pull/609) | test: cover resource filter parameter defaults and record behavior | Merged |
| [Tektrix/pinfold](https://github.com/Tektrix/pinfold) | [#13](https://github.com/Tektrix/pinfold/pull/13) | Fix tab count for group-name searches | Merged |
| [Tektrix/pinfold](https://github.com/Tektrix/pinfold) | [#14](https://github.com/Tektrix/pinfold/pull/14) | Add tests for format helpers | Merged |
| [Tektrix/pinfold](https://github.com/Tektrix/pinfold) | [#35](https://github.com/Tektrix/pinfold/pull/35) | test: add coverage for icon utility helpers | Merged |
| [Tektrix/pinfold](https://github.com/Tektrix/pinfold) | [#100](https://github.com/Tektrix/pinfold/pull/100) | Test ARIA references on settings and dashboard | Merged |
| [terraplane-org/terraplane](https://github.com/terraplane-org/terraplane) | [#114](https://github.com/terraplane-org/terraplane/pull/114) | feat: Provide feedback for invalid Terraplane commands | Merged |
| [TheVicky1/Pact_OS](https://github.com/TheVicky1/Pact_OS) | [#613](https://github.com/TheVicky1/Pact_OS/pull/613) | a11y(projects): announce accent swatch names and selection | Merged |
| [TheVicky1/Pact_OS](https://github.com/TheVicky1/Pact_OS) | [#790](https://github.com/TheVicky1/Pact_OS/pull/790) | feat(audio): add amplitude and decibel converters | Merged |
| [thiagomvas/haven](https://github.com/thiagomvas/haven) | [#160](https://github.com/thiagomvas/haven/pull/160) | feat(dashboard): refine service attention criteria (#152) | Merged |
| [timihack/authwarden](https://github.com/timihack/authwarden) | [#47](https://github.com/timihack/authwarden/pull/47) | Fix/sqlmodel user store example | Merged |
| [tonianev/eonmark](https://github.com/tonianev/eonmark) | [#17](https://github.com/tonianev/eonmark/pull/17) | fix(rules): reject zero rules version and arms cap | Merged |
| [tranquilo-art/tranquilo-app](https://github.com/tranquilo-art/tranquilo-app) | [#169](https://github.com/tranquilo-art/tranquilo-app/pull/169) | docs: audit user-facing UI strings for #33 | Merged |
| [tranquilo-art/tranquilo-app](https://github.com/tranquilo-art/tranquilo-app) | [#197](https://github.com/tranquilo-art/tranquilo-app/pull/197) | test: make shelf share tests independent of build output | Merged |
| [tranquilo-art/tranquilo-app](https://github.com/tranquilo-art/tranquilo-app) | [#198](https://github.com/tranquilo-art/tranquilo-app/pull/198) | test: tighten image proxy origin handler tests | Merged |
| [tranquilo-art/tranquilo-app](https://github.com/tranquilo-art/tranquilo-app) | [#226](https://github.com/tranquilo-art/tranquilo-app/pull/226) | fix(sitemap): add reciprocal hreflang entries | Merged |
| [tranquilo-art/tranquilo-app](https://github.com/tranquilo-art/tranquilo-app) | [#227](https://github.com/tranquilo-art/tranquilo-app/pull/227) | fix(detail): open lightbox from artwork and expand intro cards | Merged |
| [TSKVenkat/osprey](https://github.com/TSKVenkat/osprey) | [#49](https://github.com/TSKVenkat/osprey/pull/49) | Add viewer role with route-level authorization | Merged |
| [tuff-app/TUFF](https://github.com/tuff-app/TUFF) | [#43](https://github.com/tuff-app/TUFF/pull/43) | test: cover comma-containing issue area choices | Merged |
| [ujjwalv01/releaseproof](https://github.com/ujjwalv01/releaseproof) | [#141](https://github.com/ujjwalv01/releaseproof/pull/141) | test: rebuild latest published releaseproof release | Merged |
| [ujjwalv01/releaseproof](https://github.com/ujjwalv01/releaseproof) | [#142](https://github.com/ujjwalv01/releaseproof/pull/142) | ci: retain staged release verification report | Merged |
| [ujjwalv01/releaseproof](https://github.com/ujjwalv01/releaseproof) | [#143](https://github.com/ujjwalv01/releaseproof/pull/143) | ci: report scheduled live test failures | Merged |
| [ujjwalv01/releaseproof](https://github.com/ujjwalv01/releaseproof) | [#175](https://github.com/ujjwalv01/releaseproof/pull/175) | test(ci): smoke test packed CLI tarball | Merged |
| [ujjwalv01/releaseproof](https://github.com/ujjwalv01/releaseproof) | [#176](https://github.com/ujjwalv01/releaseproof/pull/176) | test(core): cover native code detection branches | Merged |
| [uttrflow/uttrflow-swift](https://github.com/uttrflow/uttrflow-swift) | [#2134](https://github.com/uttrflow/uttrflow-swift/pull/2134) | Fix picture existence checks without reading image data | Merged |
| [Valks-Terraria-Mods/PlatformHelper](https://github.com/Valks-Terraria-Mods/PlatformHelper) | [#8](https://github.com/Valks-Terraria-Mods/PlatformHelper/pull/8) | Prevent extra placement of non-placeable and multi-tile items | Merged |
| [VarshithReddy2006/DevTrack](https://github.com/VarshithReddy2006/DevTrack) | [#107](https://github.com/VarshithReddy2006/DevTrack/pull/107) | feat(projects): add project task deletion API | Merged |
| [VarshithReddy2006/DevTrack](https://github.com/VarshithReddy2006/DevTrack) | [#330](https://github.com/VarshithReddy2006/DevTrack/pull/330) | feat(contests): add contest calendar hub and countdown tools | Merged |
| [Veinar/draincheck](https://github.com/Veinar/draincheck) | [#140](https://github.com/Veinar/draincheck/pull/140) | docs: json report jq recipes | Merged |
| [vimeo/psalm](https://github.com/vimeo/psalm) | [#14070](https://github.com/vimeo/psalm/pull/14070) | Fix memory-limit option in psalm-refactor | Merged |
| [vimeo/psalm](https://github.com/vimeo/psalm) | [#16499](https://github.com/vimeo/psalm/pull/16499) | release:fix RegexIterator template variance | Merged |
| [visualfusion/feedkeeper](https://github.com/visualfusion/feedkeeper) | [#32](https://github.com/visualfusion/feedkeeper/pull/32) | docs(deployment): cover Caddy, nginx and Traefik proxies | Merged |
| [visualfusion/feedkeeper](https://github.com/visualfusion/feedkeeper) | [#70](https://github.com/visualfusion/feedkeeper/pull/70) | feat: use versioned oEmbed provider patterns | Merged |
| [vivekchand/clawmetry](https://github.com/vivekchand/clawmetry) | [#5760](https://github.com/vivekchand/clawmetry/pull/5760) | fix: surface OpenClaw session share state | Merged |
| [VladPetrariu/Qullamaggie-breakout-scanner](https://github.com/VladPetrariu/Qullamaggie-breakout-scanner) | [#25](https://github.com/VladPetrariu/Qullamaggie-breakout-scanner/pull/25) | Issue 10 expectancy confidence gate | Merged |
| [VladPetrariu/Qullamaggie-breakout-scanner](https://github.com/VladPetrariu/Qullamaggie-breakout-scanner) | [#26](https://github.com/VladPetrariu/Qullamaggie-breakout-scanner/pull/26) | fix: skip signals with ATR-floored stops | Merged |
| [VOLPAROSSA/volparossa-code](https://github.com/VOLPAROSSA/volparossa-code) | [#24](https://github.com/VOLPAROSSA/volparossa-code/pull/24) | test: cover fragmented SSE framing and invalid UTF-8 | Merged |
| [vr-patel/editmypdf](https://github.com/vr-patel/editmypdf) | [#82](https://github.com/vr-patel/editmypdf/pull/82) | fix: Improve emoji search with keywords and group names | Merged |
| [Webghost01-NG/stellar-event-sync](https://github.com/Webghost01-NG/stellar-event-sync) | [#68](https://github.com/Webghost01-NG/stellar-event-sync/pull/68) | fix: centralize diagnostic secret redaction | Merged |
| [Webghost01-NG/stellar-event-sync](https://github.com/Webghost01-NG/stellar-event-sync) | [#71](https://github.com/Webghost01-NG/stellar-event-sync/pull/71) | Issue 46 rpc fixture builders | Merged |
| [WeighInNG/WeighIn](https://github.com/WeighInNG/WeighIn) | [#509](https://github.com/WeighInNG/WeighIn/pull/509) | feat(cli): format local benchmark diff summary | Merged |
| [wheelgap/tracker](https://github.com/wheelgap/tracker) | [#252](https://github.com/wheelgap/tracker/pull/252) | fix(check): include private index in copied fix prompt | Merged |
| [wheelgap/tracker](https://github.com/wheelgap/tracker) | [#373](https://github.com/wheelgap/tracker/pull/373) | fix(checker): search upstream issues by platform for older Python gaps | Merged |
| [Xdabier/themerchantengine](https://github.com/Xdabier/themerchantengine) | [#32](https://github.com/Xdabier/themerchantengine/pull/32) | fix(admin-services): return geo validation errors as observables | Merged |
| [Xdabier/themerchantengine](https://github.com/Xdabier/themerchantengine) | [#59](https://github.com/Xdabier/themerchantengine/pull/59) | fix(admin-services): return category validation errors as observables | Merged |
| [xlebore3o4ka/llvnim23](https://github.com/xlebore3o4ka/llvnim23) | [#2](https://github.com/xlebore3o4ka/llvnim23/pull/2) | Fix/issue 1 static linking | Merged |
| [xlebore3o4ka/llvnim23](https://github.com/xlebore3o4ka/llvnim23) | [#4](https://github.com/xlebore3o4ka/llvnim23/pull/4) | Add missing LLVM target data bindings | Merged |
| [yakew7/DesignHub](https://github.com/yakew7/DesignHub) | [#56](https://github.com/yakew7/DesignHub/pull/56) | Add palette import from Coolors URLs and hex codes | Merged |
| [yakew7/DesignHub](https://github.com/yakew7/DesignHub) | [#57](https://github.com/yakew7/DesignHub/pull/57) | perf(typography): virtualize font browser | Merged |
| [yakew7/DesignHub](https://github.com/yakew7/DesignHub) | [#58](https://github.com/yakew7/DesignHub/pull/58) | feat(pwa): add offline app shell | Merged |
| [yakew7/DesignHub](https://github.com/yakew7/DesignHub) | [#288](https://github.com/yakew7/DesignHub/pull/288) | feat(effects): add highlighter text effect | Merged |
| [yakew7/DesignHub](https://github.com/yakew7/DesignHub) | [#289](https://github.com/yakew7/DesignHub/pull/289) | feat(export): add Nuxt UI v3 token format | Merged |
| [yakew7/DesignHub](https://github.com/yakew7/DesignHub) | [#290](https://github.com/yakew7/DesignHub/pull/290) | feat(background): add Memphis pattern generator | Merged |
| [yakew7/DesignHub](https://github.com/yakew7/DesignHub) | [#292](https://github.com/yakew7/DesignHub/pull/292) | feat(social): add Etsy shop banner template | Merged |
| [yakew7/DesignHub](https://github.com/yakew7/DesignHub) | [#340](https://github.com/yakew7/DesignHub/pull/340) | feat(colors): add EyeDropper support (#332) | Merged |
| [yakew7/DesignHub](https://github.com/yakew7/DesignHub) | [#570](https://github.com/yakew7/DesignHub/pull/570) | fix(i18n): translate studio page titles | Merged |
| [yakew7/Fair-Code](https://github.com/yakew7/Fair-Code) | [#526](https://github.com/yakew7/Fair-Code/pull/526) | Correct the Benefits Denial audit number | Merged |
| [yakew7/Fair-Code](https://github.com/yakew7/Fair-Code) | [#527](https://github.com/yakew7/Fair-Code/pull/527) | Correct a numerical value in `index.html` | Merged |
| [yakew7/Fair-Code](https://github.com/yakew7/Fair-Code) | [#1141](https://github.com/yakew7/Fair-Code/pull/1141) | Fix/1098 explainer python smoke tests | Merged |
| [yakew7/Fair-Code](https://github.com/yakew7/Fair-Code) | [#1212](https://github.com/yakew7/Fair-Code/pull/1212) | test: cover generated file validation edge cases | Merged |
| [yfosp/start-here](https://github.com/yfosp/start-here) | [#1054](https://github.com/yfosp/start-here/pull/1054) | Add Aaqibhafeez khan to contributors | Merged |
| [Yjnnev/Kat-Notes](https://github.com/Yjnnev/Kat-Notes) | [#6](https://github.com/Yjnnev/Kat-Notes/pull/6) | Cancel todo editing on outside click | Merged |
| [Yjnnev/Kat-Notes](https://github.com/Yjnnev/Kat-Notes) | [#10](https://github.com/Yjnnev/Kat-Notes/pull/10) | feat(todo): make list selection functional | Merged |
| [Yjnnev/Kat-Notes](https://github.com/Yjnnev/Kat-Notes) | [#11](https://github.com/Yjnnev/Kat-Notes/pull/11) | fix(todo): make deleting todos functional | Merged |
| [Yjnnev/Lab-Track](https://github.com/Yjnnev/Lab-Track) | [#27](https://github.com/Yjnnev/Lab-Track/pull/27) | feat(survey): add post-slip satisfaction survey | Merged |
| [Yjnnev/Lab-Track](https://github.com/Yjnnev/Lab-Track) | [#28](https://github.com/Yjnnev/Lab-Track/pull/28) | feat: add offline borrowing PWA support | Merged |
| [YO-WHATS-UP2/minigit](https://github.com/YO-WHATS-UP2/minigit) | [#64](https://github.com/YO-WHATS-UP2/minigit/pull/64) | docs: publish MkDocs site with GitHub Pages | Merged |
| [yoavnir/specs2016](https://github.com/yoavnir/specs2016) | [#511](https://github.com/yoavnir/specs2016/pull/511) | Dev 1.1.0 issue510 | Merged |
| [yoavnir/specs2016](https://github.com/yoavnir/specs2016) | [#515](https://github.com/yoavnir/specs2016/pull/515) | Issue #504 - generate manpage automatically | Merged |
| [yoavnir/specs2016](https://github.com/yoavnir/specs2016) | [#532](https://github.com/yoavnir/specs2016/pull/532) | docs: add TODclock conversion examples (#496) | Merged |
| [zabuton-app/meguri](https://github.com/zabuton-app/meguri) | [#571](https://github.com/zabuton-app/meguri/pull/571) | fix: open folders from anywhere on the folder card | Merged |
| [zabuton-app/meguri](https://github.com/zabuton-app/meguri) | [#951](https://github.com/zabuton-app/meguri/pull/951) | test(phone): make broken-image test deterministic | Merged |
| [zovo-one/crx-permission-risk](https://github.com/zovo-one/crx-permission-risk) | [#5](https://github.com/zovo-one/crx-permission-risk/pull/5) | feat: classify common Chrome permissions | Merged |
| [zovo-one/crx-permission-risk](https://github.com/zovo-one/crx-permission-risk) | [#6](https://github.com/zovo-one/crx-permission-risk/pull/6) | test: compile README example as doctest | Merged |

</details>

## External OSS Contribution Breakdown

<details>
<summary>Browse merged PR counts across 276 external repositories</summary>

| Repository | Merged PRs |
|---|---:|
| [Huerte/algo-solutions](https://github.com/Huerte/algo-solutions) | 21 |
| [afrigov/afrigov](https://github.com/afrigov/afrigov) | 12 |
| [DhruvHarani1/lyra](https://github.com/DhruvHarani1/lyra) | 11 |
| [JackFurton/who-would-build-a-kernel-in-java](https://github.com/JackFurton/who-would-build-a-kernel-in-java) | 10 |
| [eyadstein/leaklens](https://github.com/eyadstein/leaklens) | 9 |
| [Sekelenao/Flinkboot](https://github.com/Sekelenao/Flinkboot) | 9 |
| [yakew7/DesignHub](https://github.com/yakew7/DesignHub) | 9 |
| [ismayilzeynal/tabulint-oss-az](https://github.com/ismayilzeynal/tabulint-oss-az) | 8 |
| [Bubblegunn/ai-slop-linter](https://github.com/Bubblegunn/ai-slop-linter) | 7 |
| [moizycodes/moizy-open-source-issues](https://github.com/moizycodes/moizy-open-source-issues) | 7 |
| [AnayDhawan/UCIP](https://github.com/AnayDhawan/UCIP) | 6 |
| [Hosein-imani/hybrid-recommendation-system](https://github.com/Hosein-imani/hybrid-recommendation-system) | 6 |
| [stlynnxx/Slippery-Penguin](https://github.com/stlynnxx/Slippery-Penguin) | 6 |
| [adlerqa/wardeniq](https://github.com/adlerqa/wardeniq) | 5 |
| [BinaryBaconLabs/todo-app](https://github.com/BinaryBaconLabs/todo-app) | 5 |
| [BistaDinesh03/critique](https://github.com/BistaDinesh03/critique) | 5 |
| [blixvip/NullMotion](https://github.com/blixvip/NullMotion) | 5 |
| [creatoan/scenet](https://github.com/creatoan/scenet) | 5 |
| [eklavya2201/breakinggood](https://github.com/eklavya2201/breakinggood) | 5 |
| [francordel/kdemos](https://github.com/francordel/kdemos) | 5 |
| [komallsingh/api-contract-guardian](https://github.com/komallsingh/api-contract-guardian) | 5 |
| [nikhilb2/simple-invoicing-free-gst-billing-software](https://github.com/nikhilb2/simple-invoicing-free-gst-billing-software) | 5 |
| [Pratyush-Panda-2006/CAREERFORGE](https://github.com/Pratyush-Panda-2006/CAREERFORGE) | 5 |
| [RizgarOzan/tmp-glyph-audit](https://github.com/RizgarOzan/tmp-glyph-audit) | 5 |
| [shrihari7396/SentientGate--AI-Powered-Runtime-Security-for-Cloud-Native-Microservices](https://github.com/shrihari7396/SentientGate--AI-Powered-Runtime-Security-for-Cloud-Native-Microservices) | 5 |
| [tranquilo-art/tranquilo-app](https://github.com/tranquilo-art/tranquilo-app) | 5 |
| [ujjwalv01/releaseproof](https://github.com/ujjwalv01/releaseproof) | 5 |
| [8f4e/8f4e](https://github.com/8f4e/8f4e) | 4 |
| [biolend83/tubehaus](https://github.com/biolend83/tubehaus) | 4 |
| [bolubo/checkpoint-governor](https://github.com/bolubo/checkpoint-governor) | 4 |
| [Bubblegunn/proactive-gate](https://github.com/Bubblegunn/proactive-gate) | 4 |
| [Bytewave1/dkit](https://github.com/Bytewave1/dkit) | 4 |
| [DhruvHarani1/vega](https://github.com/DhruvHarani1/vega) | 4 |
| [embedcatalog/embedcatalog](https://github.com/embedcatalog/embedcatalog) | 4 |
| [getsotto/sotto](https://github.com/getsotto/sotto) | 4 |
| [hayagrivai-labs/sciproof](https://github.com/hayagrivai-labs/sciproof) | 4 |
| [Huseynteymurzade28/tuiba](https://github.com/Huseynteymurzade28/tuiba) | 4 |
| [jaikaran109/51_Web_Projects](https://github.com/jaikaran109/51_Web_Projects) | 4 |
| [laaielichter/Ai-edit-studio](https://github.com/laaielichter/Ai-edit-studio) | 4 |
| [MilkteaTW1/piscout](https://github.com/MilkteaTW1/piscout) | 4 |
| [pacocartones/free-llm-api-hub](https://github.com/pacocartones/free-llm-api-hub) | 4 |
| [Tektrix/pinfold](https://github.com/Tektrix/pinfold) | 4 |
| [yakew7/Fair-Code](https://github.com/yakew7/Fair-Code) | 4 |
| [aamirtechs/beforeyoupaste](https://github.com/aamirtechs/beforeyoupaste) | 3 |
| [AkulTyagi11/StarStruck](https://github.com/AkulTyagi11/StarStruck) | 3 |
| [anonhym/latelier](https://github.com/anonhym/latelier) | 3 |
| [answerLoops/answerLoops](https://github.com/answerLoops/answerLoops) | 3 |
| [argus-code-scanning/argus-codescan-mcp](https://github.com/argus-code-scanning/argus-codescan-mcp) | 3 |
| [Avenx-JS/avenx-js](https://github.com/Avenx-JS/avenx-js) | 3 |
| [blixvip/easyedit](https://github.com/blixvip/easyedit) | 3 |
| [Bubblegunn/product-engineer](https://github.com/Bubblegunn/product-engineer) | 3 |
| [cellrishi-code/claude-skills-atlas](https://github.com/cellrishi-code/claude-skills-atlas) | 3 |
| [codepiyusss/open_source_issue_contribution](https://github.com/codepiyusss/open_source_issue_contribution) | 3 |
| [deimos-hq/ratchet](https://github.com/deimos-hq/ratchet) | 3 |
| [eugenioenko/ttt](https://github.com/eugenioenko/ttt) | 3 |
| [flisk-sh/flisk](https://github.com/flisk-sh/flisk) | 3 |
| [flisk-sh/run-my-agents](https://github.com/flisk-sh/run-my-agents) | 3 |
| [gabrielmongefranco/privatium](https://github.com/gabrielmongefranco/privatium) | 3 |
| [HafidIdrissi/Time-Tracker](https://github.com/HafidIdrissi/Time-Tracker) | 3 |
| [hslee16/Archy](https://github.com/hslee16/Archy) | 3 |
| [JamshidS/aiset](https://github.com/JamshidS/aiset) | 3 |
| [knnmelprop/YAADO](https://github.com/knnmelprop/YAADO) | 3 |
| [mahanmntz/pa-varaq](https://github.com/mahanmntz/pa-varaq) | 3 |
| [MAKHMUDuz/melyar](https://github.com/MAKHMUDuz/melyar) | 3 |
| [malav2110/explain-diff-html](https://github.com/malav2110/explain-diff-html) | 3 |
| [nitturkaryash/open-bpo](https://github.com/nitturkaryash/open-bpo) | 3 |
| [openapi/gknowledge](https://github.com/openapi/gknowledge) | 3 |
| [Orbit-xyz/orbit-docs](https://github.com/Orbit-xyz/orbit-docs) | 3 |
| [rakeshnitb23/toolism](https://github.com/rakeshnitb23/toolism) | 3 |
| [rp2839/visio-mcp](https://github.com/rp2839/visio-mcp) | 3 |
| [SikamikanikoBG/patzer](https://github.com/SikamikanikoBG/patzer) | 3 |
| [stlynnxx/PartsandStock](https://github.com/stlynnxx/PartsandStock) | 3 |
| [Yjnnev/Kat-Notes](https://github.com/Yjnnev/Kat-Notes) | 3 |
| [yoavnir/specs2016](https://github.com/yoavnir/specs2016) | 3 |
| [abhi478jeetur-rgb/env-saaf](https://github.com/abhi478jeetur-rgb/env-saaf) | 2 |
| [adarshrkumar/ViaBay](https://github.com/adarshrkumar/ViaBay) | 2 |
| [adebayomoses/mcp-detector](https://github.com/adebayomoses/mcp-detector) | 2 |
| [agentsmith-tools/maintainer-agent](https://github.com/agentsmith-tools/maintainer-agent) | 2 |
| [alok-108/phantom](https://github.com/alok-108/phantom) | 2 |
| [amirbena/code-review-skill](https://github.com/amirbena/code-review-skill) | 2 |
| [arminazimi/evergreen](https://github.com/arminazimi/evergreen) | 2 |
| [basitalisandhu/agent-config-audit](https://github.com/basitalisandhu/agent-config-audit) | 2 |
| [bhargavchintam/llm-inference](https://github.com/bhargavchintam/llm-inference) | 2 |
| [BitanSarkar/coalesce-java](https://github.com/BitanSarkar/coalesce-java) | 2 |
| [btclib-org/seed-scan](https://github.com/btclib-org/seed-scan) | 2 |
| [Bubblegunn/surviving-lines](https://github.com/Bubblegunn/surviving-lines) | 2 |
| [chaoss/CollectOSS](https://github.com/chaoss/CollectOSS) | 2 |
| [codekongdev/plz](https://github.com/codekongdev/plz) | 2 |
| [connabyss/bite](https://github.com/connabyss/bite) | 2 |
| [crbtgab/housing-records](https://github.com/crbtgab/housing-records) | 2 |
| [cubrid-lab/cubrid-mcp-server](https://github.com/cubrid-lab/cubrid-mcp-server) | 2 |
| [deimos-hq/wardlatch](https://github.com/deimos-hq/wardlatch) | 2 |
| [dheerajjha/reviewer](https://github.com/dheerajjha/reviewer) | 2 |
| [enlike21/ClimbUp](https://github.com/enlike21/ClimbUp) | 2 |
| [feimacode/open-design-agent-kit](https://github.com/feimacode/open-design-agent-kit) | 2 |
| [firstcontributions/first-contributions](https://github.com/firstcontributions/first-contributions) | 2 |
| [GianlucaBave/murmury](https://github.com/GianlucaBave/murmury) | 2 |
| [gmi-software/react-native-better-maps](https://github.com/gmi-software/react-native-better-maps) | 2 |
| [got-a-page/website](https://github.com/got-a-page/website) | 2 |
| [Krrishkumar125/zod-india](https://github.com/Krrishkumar125/zod-india) | 2 |
| [laaielichter/Godotwright](https://github.com/laaielichter/Godotwright) | 2 |
| [laaielichter/Stashpad](https://github.com/laaielichter/Stashpad) | 2 |
| [lachydotmcg/capri-desktop](https://github.com/lachydotmcg/capri-desktop) | 2 |
| [LennardGeissler/blindbucket](https://github.com/LennardGeissler/blindbucket) | 2 |
| [marstr/baronial](https://github.com/marstr/baronial) | 2 |
| [McanKul/offpdf](https://github.com/McanKul/offpdf) | 2 |
| [michaelegner/architecture-intelligence-platform](https://github.com/michaelegner/architecture-intelligence-platform) | 2 |
| [mrsarthi/Chorrent](https://github.com/mrsarthi/Chorrent) | 2 |
| [nooriegarg/ContribIQ](https://github.com/nooriegarg/ContribIQ) | 2 |
| [oasamz09-ctrl/standup-digest](https://github.com/oasamz09-ctrl/standup-digest) | 2 |
| [olo-labs/olo](https://github.com/olo-labs/olo) | 2 |
| [openvibely/openvibely](https://github.com/openvibely/openvibely) | 2 |
| [oscarbol09/jvm-mcp](https://github.com/oscarbol09/jvm-mcp) | 2 |
| [PatrickAttankurugu/AfricaPEP](https://github.com/PatrickAttankurugu/AfricaPEP) | 2 |
| [purahan/ros2_lingua](https://github.com/purahan/ros2_lingua) | 2 |
| [RhinoLink-Tech/data-fabric](https://github.com/RhinoLink-Tech/data-fabric) | 2 |
| [Robert-GeorgeDev/ValidRO](https://github.com/Robert-GeorgeDev/ValidRO) | 2 |
| [rotorflight/rotorflight-lua-ethos-suite](https://github.com/rotorflight/rotorflight-lua-ethos-suite) | 2 |
| [saksham10arora-dotcom/everything-claude-codex](https://github.com/saksham10arora-dotcom/everything-claude-codex) | 2 |
| [sdlc-pro/spring-lens](https://github.com/sdlc-pro/spring-lens) | 2 |
| [seep-labs/cablegram-server](https://github.com/seep-labs/cablegram-server) | 2 |
| [skdas20/SkeoTrace](https://github.com/skdas20/SkeoTrace) | 2 |
| [snowops-oss/snowopslabs](https://github.com/snowops-oss/snowopslabs) | 2 |
| [SpiliosDimakopoulos/fintwin](https://github.com/SpiliosDimakopoulos/fintwin) | 2 |
| [StudentSuite/awesome-study-resources](https://github.com/StudentSuite/awesome-study-resources) | 2 |
| [TanbirRamim/open-source-radar](https://github.com/TanbirRamim/open-source-radar) | 2 |
| [TheVicky1/Pact_OS](https://github.com/TheVicky1/Pact_OS) | 2 |
| [VarshithReddy2006/DevTrack](https://github.com/VarshithReddy2006/DevTrack) | 2 |
| [vimeo/psalm](https://github.com/vimeo/psalm) | 2 |
| [visualfusion/feedkeeper](https://github.com/visualfusion/feedkeeper) | 2 |
| [VladPetrariu/Qullamaggie-breakout-scanner](https://github.com/VladPetrariu/Qullamaggie-breakout-scanner) | 2 |
| [Webghost01-NG/stellar-event-sync](https://github.com/Webghost01-NG/stellar-event-sync) | 2 |
| [wheelgap/tracker](https://github.com/wheelgap/tracker) | 2 |
| [Xdabier/themerchantengine](https://github.com/Xdabier/themerchantengine) | 2 |
| [xlebore3o4ka/llvnim23](https://github.com/xlebore3o4ka/llvnim23) | 2 |
| [Yjnnev/Lab-Track](https://github.com/Yjnnev/Lab-Track) | 2 |
| [zabuton-app/meguri](https://github.com/zabuton-app/meguri) | 2 |
| [zovo-one/crx-permission-risk](https://github.com/zovo-one/crx-permission-risk) | 2 |
| [aaliya1719/Odyssey](https://github.com/aaliya1719/Odyssey) | 1 |
| [aamirtechs/ratecon-reader](https://github.com/aamirtechs/ratecon-reader) | 1 |
| [Aepzie/cutline](https://github.com/Aepzie/cutline) | 1 |
| [agevenkat/vagejs](https://github.com/agevenkat/vagejs) | 1 |
| [AlphaIsYour/eno-qr-studio](https://github.com/AlphaIsYour/eno-qr-studio) | 1 |
| [AmineChr54/MeetScribe](https://github.com/AmineChr54/MeetScribe) | 1 |
| [ArijitGupta-in/geo-core](https://github.com/ArijitGupta-in/geo-core) | 1 |
| [arthurlunkes/ferrix](https://github.com/arthurlunkes/ferrix) | 1 |
| [arudaev/THD-Room-Finder](https://github.com/arudaev/THD-Room-Finder) | 1 |
| [ASDW51/DanmuFloat](https://github.com/ASDW51/DanmuFloat) | 1 |
| [ashfall-sh/unripe](https://github.com/ashfall-sh/unripe) | 1 |
| [AtiinLabs/Ito](https://github.com/AtiinLabs/Ito) | 1 |
| [atomityhq/atomity-cms](https://github.com/atomityhq/atomity-cms) | 1 |
| [BaryoDev/Vouch](https://github.com/BaryoDev/Vouch) | 1 |
| [blixvip/ai-broadcaster](https://github.com/blixvip/ai-broadcaster) | 1 |
| [blixvip/GenMotion](https://github.com/blixvip/GenMotion) | 1 |
| [blixvip/html-anime](https://github.com/blixvip/html-anime) | 1 |
| [blixvip/MotionClone](https://github.com/blixvip/MotionClone) | 1 |
| [blixvip/stick](https://github.com/blixvip/stick) | 1 |
| [blixvip/thumbnail-studio](https://github.com/blixvip/thumbnail-studio) | 1 |
| [blorpleapp/blorple](https://github.com/blorpleapp/blorple) | 1 |
| [boromat/polanon](https://github.com/boromat/polanon) | 1 |
| [brokspace/brok](https://github.com/brokspace/brok) | 1 |
| [btclib-org/btclib-wallet](https://github.com/btclib-org/btclib-wallet) | 1 |
| [Cassiiopeia/projectops](https://github.com/Cassiiopeia/projectops) | 1 |
| [chipfighter/context-attachment-manager](https://github.com/chipfighter/context-attachment-manager) | 1 |
| [chocolatey-community/chocolatey-packages](https://github.com/chocolatey-community/chocolatey-packages) | 1 |
| [codercops/discord-bot](https://github.com/codercops/discord-bot) | 1 |
| [codercops/toolbelt](https://github.com/codercops/toolbelt) | 1 |
| [ColinGPT9/clips-studio](https://github.com/ColinGPT9/clips-studio) | 1 |
| [DeandreT/ferrule](https://github.com/DeandreT/ferrule) | 1 |
| [dgesteves/onsystem](https://github.com/dgesteves/onsystem) | 1 |
| [dgesteves/signoff-ui](https://github.com/dgesteves/signoff-ui) | 1 |
| [DhanushNehru/pdf-xss-checker](https://github.com/DhanushNehru/pdf-xss-checker) | 1 |
| [DHEENA0007/typebridge](https://github.com/DHEENA0007/typebridge) | 1 |
| [dheerajjha/mcp-migrate](https://github.com/dheerajjha/mcp-migrate) | 1 |
| [dhruvmojila/poincare-memory](https://github.com/dhruvmojila/poincare-memory) | 1 |
| [dominikgobel/kern](https://github.com/dominikgobel/kern) | 1 |
| [dsx-ai-factory/workload-map](https://github.com/dsx-ai-factory/workload-map) | 1 |
| [Edwin-metcalf/MetCode](https://github.com/Edwin-metcalf/MetCode) | 1 |
| [elimu-ai/VoltAir](https://github.com/elimu-ai/VoltAir) | 1 |
| [emorgan33/worldforge](https://github.com/emorgan33/worldforge) | 1 |
| [endercodezz/BYDLO](https://github.com/endercodezz/BYDLO) | 1 |
| [Erfouni/solidworks-GPT-plugin](https://github.com/Erfouni/solidworks-GPT-plugin) | 1 |
| [fatihserhatturan/noCap](https://github.com/fatihserhatturan/noCap) | 1 |
| [featherpanel-com/translations](https://github.com/featherpanel-com/translations) | 1 |
| [Fidelis900/soroban-starter-kit](https://github.com/Fidelis900/soroban-starter-kit) | 1 |
| [fork-commit-merge/fork-commit-merge](https://github.com/fork-commit-merge/fork-commit-merge) | 1 |
| [ForNeVeR/Fabricator](https://github.com/ForNeVeR/Fabricator) | 1 |
| [Foxworks-Studios/riftward](https://github.com/Foxworks-Studios/riftward) | 1 |
| [freddychoudja/kliz-](https://github.com/freddychoudja/kliz-) | 1 |
| [G4SBO/PatchLight](https://github.com/G4SBO/PatchLight) | 1 |
| [gabrielvieiraf/finitemonkey](https://github.com/gabrielvieiraf/finitemonkey) | 1 |
| [Gautam-aman/ResQNet](https://github.com/Gautam-aman/ResQNet) | 1 |
| [ggfto/DroidDeck](https://github.com/ggfto/DroidDeck) | 1 |
| [GillMacedo/racesift](https://github.com/GillMacedo/racesift) | 1 |
| [GotinhaAzul/Drops](https://github.com/GotinhaAzul/Drops) | 1 |
| [GotUrBack-Public/MForce-Enhanced-Framework](https://github.com/GotUrBack-Public/MForce-Enhanced-Framework) | 1 |
| [GuiDobelin/citerag](https://github.com/GuiDobelin/citerag) | 1 |
| [GustavoBaranda/chatflow-agent](https://github.com/GustavoBaranda/chatflow-agent) | 1 |
| [helalrules7/tibyan](https://github.com/helalrules7/tibyan) | 1 |
| [hexlet-components/ru-my-first-pullrequest](https://github.com/hexlet-components/ru-my-first-pullrequest) | 1 |
| [higher-kinded-j/higher-kinded-j](https://github.com/higher-kinded-j/higher-kinded-j) | 1 |
| [hydope/chunkcite](https://github.com/hydope/chunkcite) | 1 |
| [ika100/sdlc-foundry](https://github.com/ika100/sdlc-foundry) | 1 |
| [isaaclins/taskboard](https://github.com/isaaclins/taskboard) | 1 |
| [JExcellence/JEHibernate](https://github.com/JExcellence/JEHibernate) | 1 |
| [jzheaux/reader](https://github.com/jzheaux/reader) | 1 |
| [KHolodilin/spring-transactional-outbox-kafka](https://github.com/KHolodilin/spring-transactional-outbox-kafka) | 1 |
| [Krrishkumar125/create-bullmq-app](https://github.com/Krrishkumar125/create-bullmq-app) | 1 |
| [kubernetes-sigs/agent-sandbox](https://github.com/kubernetes-sigs/agent-sandbox) | 1 |
| [kylemichaelreaves/budget-visualizer-app](https://github.com/kylemichaelreaves/budget-visualizer-app) | 1 |
| [lacs-project/sysknife](https://github.com/lacs-project/sysknife) | 1 |
| [Larson-Logan/medal-sync](https://github.com/Larson-Logan/medal-sync) | 1 |
| [Lennonhaha/fibemate-react-native](https://github.com/Lennonhaha/fibemate-react-native) | 1 |
| [leo-aa88/PetitePass](https://github.com/leo-aa88/PetitePass) | 1 |
| [lingdojo/kana-dojo](https://github.com/lingdojo/kana-dojo) | 1 |
| [livesport/homer](https://github.com/livesport/homer) | 1 |
| [Louayzouaoui1/claude-hud](https://github.com/Louayzouaoui1/claude-hud) | 1 |
| [Manny-Minecraft/CreateMobGrinding](https://github.com/Manny-Minecraft/CreateMobGrinding) | 1 |
| [marcovisona/arca](https://github.com/marcovisona/arca) | 1 |
| [MeshLive/meshlive-android](https://github.com/MeshLive/meshlive-android) | 1 |
| [midtownrobotics/Gearbox](https://github.com/midtownrobotics/Gearbox) | 1 |
| [modrollstudio/Modroll-Studio-Website](https://github.com/modrollstudio/Modroll-Studio-Website) | 1 |
| [Mr-Dark-debug/Moonfold](https://github.com/Mr-Dark-debug/Moonfold) | 1 |
| [MustacheCase/zanadir](https://github.com/MustacheCase/zanadir) | 1 |
| [Muvon/octoweb](https://github.com/Muvon/octoweb) | 1 |
| [nahaktarun/godevtool](https://github.com/nahaktarun/godevtool) | 1 |
| [Nauro-AI/nauro](https://github.com/Nauro-AI/nauro) | 1 |
| [necoz-oss/is-kit](https://github.com/necoz-oss/is-kit) | 1 |
| [netweir/netweir](https://github.com/netweir/netweir) | 1 |
| [ngpdf/ngpdf](https://github.com/ngpdf/ngpdf) | 1 |
| [nicanor-korir/kenya-regions](https://github.com/nicanor-korir/kenya-regions) | 1 |
| [NimbleBrainInc/nimblebrain](https://github.com/NimbleBrainInc/nimblebrain) | 1 |
| [nishal21/NekoDroid](https://github.com/nishal21/NekoDroid) | 1 |
| [noruzzamans/gslider-blocks](https://github.com/noruzzamans/gslider-blocks) | 1 |
| [nrzz/claude-code-notify](https://github.com/nrzz/claude-code-notify) | 1 |
| [nrzz/claude-cost-guard](https://github.com/nrzz/claude-cost-guard) | 1 |
| [NycolazSec/tcpcat](https://github.com/NycolazSec/tcpcat) | 1 |
| [omarelshamy25x/shamy-arabic-nlp](https://github.com/omarelshamy25x/shamy-arabic-nlp) | 1 |
| [Open-Glassbeetle/glassbeetle](https://github.com/Open-Glassbeetle/glassbeetle) | 1 |
| [open-telemetry/opentelemetry-kotlin](https://github.com/open-telemetry/opentelemetry-kotlin) | 1 |
| [openapi/contributors](https://github.com/openapi/contributors) | 1 |
| [openslop/openslop](https://github.com/openslop/openslop) | 1 |
| [OpenWave-India/modeldiff](https://github.com/OpenWave-India/modeldiff) | 1 |
| [osrep/Runes2P.jl](https://github.com/osrep/Runes2P.jl) | 1 |
| [perfectmodelslab/ComfyUI-PerfectLab](https://github.com/perfectmodelslab/ComfyUI-PerfectLab) | 1 |
| [petertzy/deeplocal-chat-adapter](https://github.com/petertzy/deeplocal-chat-adapter) | 1 |
| [petertzy/markdown-reader](https://github.com/petertzy/markdown-reader) | 1 |
| [PINNeAPPle-Labs/PINNeAPPle](https://github.com/PINNeAPPle-Labs/PINNeAPPle) | 1 |
| [Prabodh-dev/fairly](https://github.com/Prabodh-dev/fairly) | 1 |
| [pug-sh/pug](https://github.com/pug-sh/pug) | 1 |
| [rafaelsilvabr/pdfHandler](https://github.com/rafaelsilvabr/pdfHandler) | 1 |
| [rayl15/OpenVision](https://github.com/rayl15/OpenVision) | 1 |
| [recodehive/Opensource-practice](https://github.com/recodehive/Opensource-practice) | 1 |
| [rohit746/pdf-view.nvim](https://github.com/rohit746/pdf-view.nvim) | 1 |
| [scs0209/claude-locator](https://github.com/scs0209/claude-locator) | 1 |
| [sdageltc/agent-durability-bench](https://github.com/sdageltc/agent-durability-bench) | 1 |
| [sdageltc/letitloop](https://github.com/sdageltc/letitloop) | 1 |
| [semlith/semlith](https://github.com/semlith/semlith) | 1 |
| [sid-lakhani/erml](https://github.com/sid-lakhani/erml) | 1 |
| [stlynnxx/EclecticElectronics](https://github.com/stlynnxx/EclecticElectronics) | 1 |
| [Tawjjeh/TalebElm](https://github.com/Tawjjeh/TalebElm) | 1 |
| [terraplane-org/terraplane](https://github.com/terraplane-org/terraplane) | 1 |
| [thiagomvas/haven](https://github.com/thiagomvas/haven) | 1 |
| [timihack/authwarden](https://github.com/timihack/authwarden) | 1 |
| [tonianev/eonmark](https://github.com/tonianev/eonmark) | 1 |
| [TSKVenkat/osprey](https://github.com/TSKVenkat/osprey) | 1 |
| [tuff-app/TUFF](https://github.com/tuff-app/TUFF) | 1 |
| [uttrflow/uttrflow-swift](https://github.com/uttrflow/uttrflow-swift) | 1 |
| [Valks-Terraria-Mods/PlatformHelper](https://github.com/Valks-Terraria-Mods/PlatformHelper) | 1 |
| [Veinar/draincheck](https://github.com/Veinar/draincheck) | 1 |
| [vivekchand/clawmetry](https://github.com/vivekchand/clawmetry) | 1 |
| [VOLPAROSSA/volparossa-code](https://github.com/VOLPAROSSA/volparossa-code) | 1 |
| [vr-patel/editmypdf](https://github.com/vr-patel/editmypdf) | 1 |
| [WeighInNG/WeighIn](https://github.com/WeighInNG/WeighIn) | 1 |
| [yfosp/start-here](https://github.com/yfosp/start-here) | 1 |
| [YO-WHATS-UP2/minigit](https://github.com/YO-WHATS-UP2/minigit) | 1 |
| **Total** | **614** |

</details>

## Engineering Themes

- **Backend and APIs:** contract enforcement, configuration validation, persistence adapters, and safe state transitions.
- **Reliability and security:** concurrency controls, authorization boundaries, input validation, and regression prevention.
- **Developer tooling:** CLI JSON/report modes, parser and type-inference improvements, and contributor workflows.
- **Quality engineering:** property-based fuzzing, contract suites, integration tests, and deterministic regression coverage.
- **Java/JVM and TypeScript/JavaScript:** contributions across backend services, command-line tools, and web components.

## Audit Methodology

<details>
<summary>Counting rules and automation details</summary>

The broader audit currently discovers **1166 authored GitHub pull requests** for `Aaqibhafeezkhan`. This is a public Search API total, not a count of merged contributions. The verified OSS ledger counts merged PRs after filtering configured non-external namespaces.

- **Namespace handling:** The automation excludes configured personal, organizational, portfolio, and internal namespaces. The `Aaqib-OSS` organization is excluded because it hosts personal forks; PRs merged only into those forks are not upstream OSS contributions. Update `EXCLUDED_GITHUB_OWNERS` in the workflow when the namespace list changes.
- **Fork handling:** A merged PR is attributed to the external upstream repository where it lands, not to the contributor's fork.
- **Historical retention:** `data/contributions.json` is the durable contribution ledger. Previously recorded merged PRs remain included if an upstream repository is deleted, made private, or disappears from GitHub Search.
- **Stable identity:** Contributions are deduplicated by immutable GitHub repository ID and PR number, with the global PR ID as a fallback. Repository names are display metadata and may change after a rename or transfer.
- **Authored-PR high-water mark:** The published public authored-PR total never decreases below the highest previously observed public count. The latest raw Search API observation is retained separately for diagnostics.
- **Deterministic updates:** Existing contribution descriptions are preserved; new entries use PR titles until refined. Re-running without new contribution data produces no README change.

</details>

## Automation

GitHub Actions refreshes this date-free ledger daily or on manual workflow dispatch. Audit generation and source validation run as separate workflows so a routine data refresh does not repeat the full test, static-analysis, and build pipeline.

The audit is implemented as a standard-library-only Go program. The dedicated Go CI workflow runs regression tests with the race detector and coverage, runs `go vet`, and builds a statically linked Linux executable every Sunday at 04:00 UTC or when manually dispatched. It does not run on pushes, merges, or pull request events. Both workflows use the Go build cache and a shallow checkout. The audit workflow runs the program directly with `go run`, avoiding a separate build step immediately before execution. No Node.js, npm, TypeScript, or third-party Go modules are installed.

The workflows:

1. validate the Go source weekly or on manual workflow dispatch;
2. refresh the ledger daily or on manual dispatch without rerunning source-validation steps;
3. query GitHub and merge discovered PRs into the durable historical ledger;
4. regenerate date-free contribution rows and technical summaries;
5. commit README and ledger changes to `main` only when content changes.

The scheduled audit still performs the existing complete Search API reconciliation. Incremental discovery is intentionally not enabled until it has its own durable checkpoint, overlap window, and failure-safe reconciliation tests.

## Contribution Counting Rules

Only merged pull requests to external upstream repositories appear in the verified ledger. Open PRs, issue work, fork-only commits, and unmerged changes are not counted as completed contributions.
