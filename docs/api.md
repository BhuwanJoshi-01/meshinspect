# API reference

All routes live under `/api/v1` except `/healthz`. Every route below needs
an `Authorization: Bearer <token>` header except `/healthz`, the register
and login routes. Tokens are HS256 JWTs with a 24-hour lifetime; passwords
are hashed with argon2id.

Error responses are `{"error": "human readable message"}` with the matching
HTTP status.

## Health

| method | path     | success | notes                       |
| ------ | -------- | ------- | --------------------------- |
| GET    | /healthz | 200     | `{"status": "ok"}`; no auth |

## Accounts

| method | path           | body                | success | notes                                                         |
| ------ | -------------- | ------------------- | ------- | ------------------------------------------------------------- |
| POST   | /auth/register | `{email, password}` | 201     | creates user and default project; 409 if the email exists     |
| POST   | /auth/login    | `{email, password}` | 200     | 401 on wrong credentials; the same message for unknown emails |
| GET    | /auth/me       | -                   | 200     | the authenticated user                                        |

## Projects

| method | path                  | body     | success | notes                                       |
| ------ | --------------------- | -------- | ------- | ------------------------------------------- |
| GET    | /projects             | -        | 200     | default project first                       |
| POST   | /projects             | `{name}` | 201     | 422 on empty or over-long name              |
| PATCH  | /projects/{projectID} | `{name}` | 200     | owner-scoped                                |
| DELETE | /projects/{projectID} | -        | 200     | the default project cannot be deleted (404) |

## Meshes

| method | path                      | body                                       | success | notes                                                                                   |
| ------ | ------------------------- | ------------------------------------------ | ------- | --------------------------------------------------------------------------------------- |
| POST   | /meshes                   | multipart: file, unit, optional project_id | 201     | 413 over the size limit; 422 on bad extension, bad content, bad unit or unknown project |
| GET    | /meshes                   | -                                          | 200     | caller's meshes, newest first                                                           |
| GET    | /meshes/{meshID}          | -                                          | 200     | mesh plus newest job and latest analysis                                                |
| GET    | /meshes/{meshID}/file     | -                                          | 200     | stored bytes; 404 for other owners                                                      |
| GET    | /meshes/{meshID}/analysis | -                                          | 200     | job status plus stored stats and issues when finished                                   |
| GET    | /meshes/{meshID}/analyses | -                                          | 200     | inspection history, newest first                                                        |

Units must be one of `mm`, `cm`, `m`, `in`; MeshInspect never infers them.
The file content is sniffed against the declared extension, so a mislabelled
upload is rejected instead of stored.

## Jobs

| method | path                 | success | notes                                                                          |
| ------ | -------------------- | ------- | ------------------------------------------------------------------------------ |
| GET    | /jobs/{jobID}        | 200     | polling endpoint                                                               |
| GET    | /jobs/{jobID}/events | 200     | `text/event-stream`; one `status` event per change, closes at a terminal state |
| POST   | /jobs/{jobID}/cancel | 200     | 409 once the job finished                                                      |

## Analyses, reports and comparisons

| method | path                               | body               | success | notes                                                      |
| ------ | ---------------------------------- | ------------------ | ------- | ---------------------------------------------------------- |
| GET    | /analyses/{analysisID}/report.json | -                  | 200     | canonical JSON envelope, attachment download               |
| POST   | /analyses/{analysisID}/reports     | `{format: "html"}` | 201     | renders, stores under data/reports, returns a download url |
| GET    | /reports/{reportID}/download       | -                  | 200     | stored HTML report                                         |
| POST   | /comparisons                       | `{meshA, meshB}`   | 201     | both meshes must share a project and a unit; 422 otherwise |
| GET    | /comparisons/{comparisonID}        | -                  | 200     | status plus result when finished                           |

The JSON report follows the shared-types `Report` envelope:
`{schemaVersion, generatedAt, mesh, analysis}` where `analysis` is the
`AnalysisResult` the engine stored.

## Statuses

Jobs and comparisons move through `queued → running → succeeded | failed |
cancelled`. The worker claims with `FOR UPDATE SKIP LOCKED`, enforces a time
limit and checks for cancellation before storing results.
