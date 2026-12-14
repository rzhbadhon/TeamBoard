| Row | Role | Action | Expected | Actual | Result | Extra |
|---|---|---|---|---|---|---|
| 1 Manage users/teams | admin | POST /users (valid) | 201 | 201 | PASS |  |
| 1 Manage users/teams | lead | POST /users | 403 | 403 | PASS |  |
| 1 Manage users/teams | member | POST /users | 403 | 403 | PASS |  |
| 1 Manage users/teams | viewer | POST /users | 403 | 403 | PASS |  |
| 1 Manage users/teams | lead | GET /users | 403 | 403 | PASS |  |
| 1 Manage users/teams | member | GET /users | 403 | 403 | PASS |  |
| 1 Manage users/teams | viewer | GET /users | 403 | 403 | PASS |  |
| 1 Manage users/teams | admin | GET /users | 200 | 200 | PASS |  |
| 1 Manage users/teams | admin | PATCH /users/:id | 200 | 200 | PASS |  |
| 1 Manage users/teams | lead | PATCH /users/:id | 403 | 403 | PASS |  |
| 1 Manage users/teams | member | PATCH /users/:id | 403 | 403 | PASS |  |
| 1 Manage users/teams | viewer | PATCH /users/:id | 403 | 403 | PASS |  |
| 1 Manage users/teams | admin | POST /teams (valid) | 201 | 201 | PASS |  |
| 1 Manage users/teams | admin | PATCH /teams/:id | 200 | 200 | PASS |  |
| 1 Manage users/teams | lead | PATCH /teams/:id | 403 | 403 | PASS |  |
| 1 Manage users/teams | member | PATCH /teams/:id | 403 | 403 | PASS |  |
| 1 Manage users/teams | viewer | PATCH /teams/:id | 403 | 403 | PASS |  |
| 1 Manage users/teams | lead | POST /teams | 403 | 403 | PASS |  |
| 1 Manage users/teams | member | POST /teams | 403 | 403 | PASS |  |
| 1 Manage users/teams | viewer | POST /teams | 403 | 403 | PASS |  |
| 2 Create/edit/assign/delete tasks | admin | POST /tasks (other team) | 201 | 201 | PASS |  |
| 2 Create/edit/assign/delete tasks | lead | POST /tasks (own team) | 201 | 201 | PASS |  |
| 2 Create/edit/assign/delete tasks | lead | POST /tasks (other team) | 403 | 403 | PASS |  |
| 2 Create/edit/assign/delete tasks | member | POST /tasks | 403 | 403 | PASS |  |
| 2 Create/edit/assign/delete tasks | viewer | POST /tasks | 403 | 403 | PASS |  |
| 2 Create/edit/assign/delete tasks | admin | PATCH /tasks/:id (own/all) | 200 | 200 | PASS |  |
| 2 Create/edit/assign/delete tasks | lead | PATCH /tasks/:id (own/all) | 200 | 200 | PASS |  |
| 2 Create/edit/assign/delete tasks | lead | PATCH /tasks/:id (other team) | 403 | 403 | PASS |  |
| 2 Create/edit/assign/delete tasks | member | PATCH /tasks/:id | 403 | 403 | PASS |  |
| 2 Create/edit/assign/delete tasks | viewer | PATCH /tasks/:id | 403 | 403 | PASS |  |
| 2 Create/edit/assign/delete tasks | lead | DELETE /tasks/:id (own team) | 204 | 204 | PASS |  |
| 2 Create/edit/assign/delete tasks | admin | DELETE /tasks/:id (all) | 204 | 204 | PASS |  |
| 2 Create/edit/assign/delete tasks | lead | DELETE /tasks/:id (other team) | 403 | 403 | PASS |  |
| 2 Create/edit/assign/delete tasks | member | DELETE /tasks/:id | 403 | 403 | PASS |  |
| 2 Create/edit/assign/delete tasks | viewer | DELETE /tasks/:id | 403 | 403 | PASS |  |
| 3 Change status | admin | POST status (any team) | 200 | 200 | PASS |  |
| 3 Change status | lead | POST status (own team) | 200 | 200 | PASS |  |
| 3 Change status | lead | POST status (other team) | 403 | 403 | PASS |  |
| 3 Change status | member | POST status (own task) | 200 | 200 | PASS |  |
| 3 Change status | member | POST status (other task) | 403 | 403 | PASS |  |
| 3 Change status | member | POST status done (forbidden) | 403 | 403 | PASS |  |
| 3 Change status | member | POST blocked without reason | 400 | 400 | PASS |  |
| 3 Change status | member | POST blocked with reason | 200 | 200 | PASS |  |
| 3 Change status | viewer | POST status | 403 | 403 | PASS |  |
| 4 Approve review→done | admin | POST approve (any team) | 200 | 200 | PASS |  |
| 4 Approve review→done | lead | POST approve (own team) | 200 | 200 | PASS |  |
| 4 Approve review→done | lead | POST approve (other team) | 403 | 403 | PASS |  |
| 4 Approve review→done | member | POST approve | 403 | 403 | PASS |  |
| 4 Approve review→done | viewer | POST approve | 403 | 403 | PASS |  |
| 5 See tasks | admin | GET /tasks scope | 200 | 200 | PASS | scope-ok teams=Development|Operations|Interns count=34 |
| 5 See tasks | lead | GET /tasks scope | 200 | 200 | PASS | scope-ok teams=Development count=17 |
| 5 See tasks | member | GET /tasks scope | 200 | 200 | PASS | scope-ok teams=Development count=13 |
| 5 See tasks | viewer | GET /tasks scope | 200 | 200 | PASS | scope-ok teams=Development|Operations|Interns count=34 |
| 5 See tasks | admin | GET /tasks/33 | 200 | 200 | PASS |  |
| 5 See tasks | viewer | GET /tasks/33 | 200 | 200 | PASS |  |
| 5 See tasks | lead | GET /tasks/33 | 403 | 403 | PASS |  |
| 5 See tasks | member | GET /tasks/32 | 403 | 403 | PASS |  |
| 5 See tasks | member | GET /tasks/31 | 200 | 200 | PASS |  |
| 6 Comment/attach | admin | POST comment (allowed) | 201 | 201 | PASS |  |
| 6 Comment/attach | admin | POST attachment | 201 | 201 | PASS |  |
| 6 Comment/attach | lead | POST comment (allowed) | 201 | 201 | PASS |  |
| 6 Comment/attach | lead | POST attachment | 201 | 201 | PASS |  |
| 6 Comment/attach | lead | POST comment (other team) | 403 | 403 | PASS |  |
| 6 Comment/attach | member | POST comment (allowed) | 201 | 201 | PASS |  |
| 6 Comment/attach | member | POST attachment | 201 | 201 | PASS |  |
| 6 Comment/attach | member | POST comment (other user) | 403 | 403 | PASS |  |
| 6 Comment/attach | viewer | POST comment (allowed) | 201 | 201 | PASS |  |
| 6 Comment/attach | viewer | POST attachment | 201 | 201 | PASS |  |
| 6 Comment/attach | lead | POST attachment (forbidden) | 403 | 403 | PASS |  |
| 6 Comment/attach | member | POST attachment (forbidden) | 403 | 403 | PASS |  |
| 7 Post announcements | admin | POST audience=everyone | 201 | 201 | PASS |  |
| 7 Post announcements | lead | POST audience=team (own) | 201 | 201 | PASS |  |
| 7 Post announcements | lead | POST audience=everyone | 403 | 403 | PASS |  |
| 7 Post announcements | member | POST audience=everyone | 403 | 403 | PASS |  |
| 7 Post announcements | viewer | POST audience=leads | 201 | 201 | PASS |  |
| 7 Post announcements | viewer | POST audience=everyone | 201 | 201 | PASS |  |
| 7 Post announcements | viewer | POST audience=team | 403 | 403 | PASS |  |
| 7 Post announcements | admin | GET announcements visibility (leads audience) | 200 | 200 | PASS | visibility-ok seesLeads=true total=4 |
| 7 Post announcements | lead | GET announcements visibility (leads audience) | 200 | 200 | PASS | visibility-ok seesLeads=true total=4 |
| 7 Post announcements | member | GET announcements visibility (leads audience) | 200 | 200 | PASS | visibility-ok seesLeads=false total=3 |
| 7 Post announcements | intern | GET announcements visibility (leads audience) | 200 | 200 | PASS | visibility-ok seesLeads=false total=2 |
| 7 Post announcements | viewer | GET announcements visibility (leads audience) | 200 | 200 | PASS | visibility-ok seesLeads=true total=3 |
| 5 See tasks (dashboard) | admin | GET /dashboard | 200 | 200 | PASS |  |
| 5 See tasks (dashboard) | lead | GET /dashboard | 403 | 403 | PASS |  |
| 5 See tasks (dashboard) | member | GET /dashboard | 403 | 403 | PASS |  |
| 5 See tasks (dashboard) | viewer | GET /dashboard | 200 | 200 | PASS |  |
