# FolderStructure API Postman Collection

## Import and configure

Import `FolderStructure.postman_collection.json` in Postman, then open its
collection variables. `base_url` defaults to `http://localhost:8787`, matching
`app.host` and `app.port` in `config/config.yaml`. Change it if the API is
running elsewhere.

Set `user_name`, `user_email`, and `user_password` before running Register.
Use a unique valid email and a password 8–72 bytes long. The collection has no
real credentials or secrets. If using an existing account, skip Register and
set `user_email` and `user_password` before Login.

## Authentication and variables

Register and Login are public. The Login test script reads `access_token`,
`refresh_token`, and `user.id` from the actual response and saves them as
`access_token`, `refresh_token`, and `user_id` collection variables. Register
also saves `user_id`. Refresh rotates and updates both tokens. Protected
requests inherit collection-level Bearer authentication; public endpoints
override it.

Successful category creation saves `category_id`. Each successful transaction
creation saves `transaction_id`. Report submission saves `report_job_id`.
Library creation currently returns only a message, so **Get All Libraries**
matches the generated library name and captures its integer ID as
`library_id`.

Optional ownership tests use `other_user_email` and `other_user_password`.
Configure credentials for a distinct second account; the collection includes
requests to register/login that account and use its category/transaction.
Dependent ownership requests skip if the second-account variables/resources
are not available.

## Recommended execution order

1. **Authentication:** Register (or skip for an existing account), Login,
   then optionally Refresh and Logout. A successful Logout revokes the saved
   refresh token; subsequent authenticated requests can continue while the
   access token remains valid.
2. **Users:** Health Check, profile requests, then optional second-user
   registration and login. `/users` requires an admin token. Account
   soft-delete is skipped unless `allow_user_deletion=true`; only run it on a
   disposable account.
3. **Categories:** Create, list, retrieve, update, and negative cases.
   Optional cross-user lookup needs the other user's category. Run category
   soft deletion after transaction tests if existing data should remain
   accessible.
4. **Transactions:** Create income and expense records, then list, retrieve,
   update, filters/sort/pagination, and summaries. Optional other-user tests
   require the second account and its category.
5. **Financial Reports:** Submit a report and poll its status.
6. **Library:** Create, list (captures `library_id`), retrieve, update, then
   soft delete. The library routes are public and use numeric IDs.
7. **Todo:** No requests are included because Todo routes are not registered
   in the active router.

## Asynchronous financial report generation

Send **Submit Financial Report** with `start_date` and `end_date` in
`YYYY-MM-DD` format. The API returns HTTP 202 with a job response and the test
script saves its ID. Send **Get Financial Report Status** repeatedly with the
same collection selected. The response can be `pending`, `processing`,
`completed`, or `failed`; completion may happen before the first status read.
Tests validate each state's applicable response shape: completed jobs include
summary/daily result data, failed jobs include an error, and in-progress jobs
need not have a result yet. The job manager is in-memory, so jobs are not
available after an application restart.

## Registered endpoint inventory

All paths below are relative to `base_url`.

| Group | Method | Path | Notes |
| --- | --- | --- | --- |
| Authentication | POST | `/users/register` | Public |
| Authentication | POST | `/users/login` | Public |
| Authentication | POST | `/users/refresh` | Public; rotates refresh token |
| Authentication | POST | `/users/logout` | Bearer required |
| Users | GET | `/healthcheck` | Public |
| Users | GET | `/users/me` | Bearer required |
| Users | PUT | `/users/me` | Bearer required |
| Users | DELETE | `/users/me` | Bearer required; soft delete |
| Users | GET | `/users` | Bearer + admin role; page, limit, role, search, sort, order |
| Categories | POST | `/categories` | Bearer required |
| Categories | GET | `/categories` | Bearer required |
| Categories | GET | `/categories/{id}` | Bearer required |
| Categories | PUT | `/categories/{id}` | Bearer required |
| Categories | DELETE | `/categories/{id}` | Bearer required; soft delete |
| Transactions | POST | `/transactions` | Bearer required |
| Transactions | GET | `/transactions/all` | Bearer required |
| Transactions | GET | `/transactions/{id}` | Bearer required |
| Transactions | PUT | `/transactions/{id}` | Bearer required |
| Transactions | GET | `/transactions` | Bearer; filters, page/limit, sort/order |
| Transactions | GET | `/transactions/summary` | Bearer; requires start_date/end_date |
| Transactions | GET | `/transactions/daily-summary` | Bearer; requires start_date/end_date |
| Financial Reports | POST | `/reports/financial` | Bearer; asynchronous, returns 202 |
| Financial Reports | GET | `/reports/financial/{id}` | Bearer; job status/result |
| Library | GET | `/libraries` | Public |
| Library | GET | `/libraries/{id}` | Public; positive integer ID |
| Library | POST | `/libraries` | Public |
| Library | PUT | `/libraries/{id}` | Public |
| Library | DELETE | `/libraries/{id}` | Public; soft delete |

## Implementation gaps and response caveats

- Todo handler functions exist, but `TodoRoutes` is not called from
  `initiator/routing.go`; its Get All, Get By ID, and Soft Delete handlers are
  empty. No Todo endpoint is currently registered.
- Product routes are defined but the call to `ProductRoute` is commented out
  in `initiator/routing.go`. No Products folder or requests are included.
- Library creation does not return the created record or its ID; the
  collection obtains it from the following list response.
- The transaction service rejects invalid transaction types, but the current
  handler sends a generic HTTP 500 for that service error. Attempts to use a
  category unavailable to the authenticated user also currently surface as
  HTTP 500 on transaction creation. The negative requests assert these current
  responses rather than inventing a client-error status.
- Transaction updates currently pass the transaction ID as the database
  ownership `user_id` argument instead of the authenticated user ID. The
  update request expects HTTP 200 and can expose this implementation bug as a
  not-found response.
- `/users` cannot return a successful list for a normal user: role middleware
  requires `admin`. Its test accepts the actual 403 for normal accounts and
  validates pagination metadata when run with an admin token.
