# V2 command QA • 12 December 2026

Tested c0ffc29 plus local fixes using TPC Test in Dev TPC, beta CoreAPI and FlightCrew, and the in-memory cache. The live run suppressed the startup GIF. Temporary channel and role mappings isolated posts, giveaway reset and rating changes. All 34 commands were invoked. A pass means the scenario below worked, not that every input or permission combination was covered.

| Commands | Live result |
|---|---|
| /ping, /dad-joke | Pong and joke received |
| /airport, /metar, /taf, /charts | JFK and KJFK lookups worked. Airport and METAR handled ZZZZ without hanging |
| /hours, /sync, /get-online-members | Hours returned, temporary ATC and pilot roles assigned, empty online list handled |
| /sop-post | Three posts plus confirmation. Giveaway button added and removed the temporary role |
| /charters-aircraft-request, /charters-ferry-request, /charters-join | Denied without pilot role. With temporary role, forms posted requests |
| /training-request | Form submitted and confirmed |
| /get-callsign, /member-info | Both reported the unset callsign after the fix |
| /add-log | **Passed on retest.** The retired SDK route returned 410. The corrected POST to `/api/users/audit-logs/new` returned 201 with matching member, submitter and text. Discord confirmed privately. One labeled QA note remains in FlightCrew beta. |
| /fcp-link, /staff-vacancies, /server-commands, /training-faq | Responses rendered. Linked destinations not tested |
| /member-count, /next-flight, /active-threads | Count returned. Empty flight and thread states rendered |
| /rank, /leaderboard | Rank and two-member leaderboard rendered. No second page available |
| /set-user-no-xp, /givexp, /removexp | Disabled XP rejected an award. Enabled XP, went from 538 to 539 to 538, restored disabled state, verified rank |
| /giveaway, /perks-giveaway, /reset-giveaway | Both drew a winner. Reset removed one temporary role. Admin default verified via Discord API. No second non-admin account tested |
| /idea, /idea-admin | Created two ideas. Consider, approve, edit-reason, implement and deny worked after fetching saved message IDs. Both archive paths confirmed |

## Jobs and limits

Event and AIRAC reminder jobs exited successfully outside a qualifying send window. Quiz posted and accepted a button answer. The immediate answer run used a different question. CoreAPI selects active for next and old for current. Verify a scheduled rotation before release. The test build skipped the shared response reset and restricted awards to the QA account. The beta quiz response and question mapping may remain. Redis persistence, concurrent live users, long-running stability, other self-role buttons and scheduled delivery remain unverified.

The bot was stopped. Removed the private channel, five temporary roles and both test suggestions. Verified original member roles. Dev command registrations remain updated. No production deployment or push.

The final build, go vet ./... and go test -count=1 -race ./... passed. Live checks were incremental across fixes. The last wording edits were verified by build only.

## Second pass — stress and failure testing

**Hold release.** The normal suite passed ten shuffled runs under the race detector with an isolated Redis server. A separate failure-injection test still reproduces duplicate rewards across job retries. Run `go test -tags qa_replay -run TestJobReplay -v ./cron-jobs/quiz` to reproduce it without using Discord or the backend. This test deliberately fails until the retry bug is resolved.

| Scenario | Observation and retest |
|---|---|
| 100 simultaneous one-point awards to one member | One run saved only 20. Per-member locking now preserves all 100 in a single process. Separate bot and cron processes can still overwrite one another. |
| Level transitions | Up and down through levels 1–500 passed. These tests check the math, not live role delivery. |
| Quiz data | Two entries for the same winner awarded 50 XP. Now awards 25 once per guild per run. Verified case and whitespace normalization, invalid answer rejection before reset, guild-specific announcements, disabled XP and 200 winners with split messages. |
| Quiz job replay | After an award succeeds and resetting responses fails, retrying the job still produced 50 XP and two announcements. A durable award identifier tied to the quiz occurrence, guild and member must be enforced atomically with the XP write. The current job also resets responses after per-guild errors. |
| Pagination | At 11 entries the first page reused a button ID. Fixed and checked every page through 10,000 entries. Discord accepted generated first, middle and final controls in a temporary Dev TPC channel, which was removed. |
| Permissions and forms | Checked default permissions for ten restricted commands. Simulated missing Charter role configuration and missing members for all three forms. Added a second pilot check on submit. Malformed rows and oversized Unicode fields are rejected. Self-role buttons now change only the selected role. |
| Backend faults | Simulated 401, 403, 404, 429, 500, 503, 504 and timeout. Corrected missing-user detection so an ID containing 404 cannot turn an unrelated failure into a new user. |
| Cache and config | Fixed expiry in the memory fallback. Tested expiry and reconnect against temporary Redis 7.4.7 via local socket. Exercised concurrent reads and swaps of configuration snapshots. |

Only the leaderboard component payloads were sent to live Discord in this pass. No live overload, second member account, long soak, shared reset or production calls. Scheduled rotation remains unverified. The audit route was fixed in a later targeted retest. Redis tests run when QA_REDIS_SOCKET points to an isolated test socket. The temporary server was stopped.

## Rotation verification and release readiness

The two different answers seen in a back-to-back run are expected. CoreAPI Go reads the active row for next and the old row for current. Its cron task copies the previous active flag into the old flag while selecting the next active row. The two SQL assignments from the scheduler passed 1,000 in-memory SQLite transitions. Read-only beta checks found distinct current and next IDs and retrieved the QA member’s answer A for the active question. No shared reset was run.

Before enabling scheduled quizzes, verify the deployed backend rotates exactly once and that the bot runs answer then question after rotation. GitOps main showed a Laravel rotation job at 14:15 and no bot quiz jobs. The CoreAPI Go deployment had zero replicas in that manifest. These are repository observations, not confirmation of the live cluster. The Go scheduler and Laravel job must not both rotate the same dataset.

Beta had 16 Discord question mappings with four repeated question IDs. The active question had two mappings. CoreAPI Go selects one by question ID using LIMIT 1 without ordering. The QA response was found, but repeated questions can pick a stale message. Verify occurrence-specific response lookup before relying on automatic awards.
