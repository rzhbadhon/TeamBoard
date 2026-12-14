| Flow | Result | Detail |
|---|---|---|
| admin login lands on /overview with 4 stat cards | PASS | url=/overview cards=4 |
| overview cards equal /dashboard totals and lists equal payload | PASS | dom=[{"label":"Done","value":1},{"label":"In progress","value":10},{"label":"Blocked","value":4},{"label":"Overdue","value":4}] api={"Done":1,"In progress":10,"Blocked":4,"Overdue":4} teams=3/3 attention=4/4 |
| viewer sees the same overview | PASS | values=1,10,4,4 |
| temporary password forces /change-password, then lands on empty member week | PASS | url=/change-password empty=true weekCards=2 |
| lead creates and assigns a task in the real UI | PASS | task=31 team=1 assignee=3 status=todo |
| member moves own task to Review in the drawer | PASS | status=review |
| member adds a comment in the browser | PASS | comments=1 |
| lead approves Review to Done in the browser | PASS | status=done |
| member blocks own task and the reason is shown | PASS | status=blocked reason=Waiting on VPN access for the audit |
| overdue task is visibly labelled | PASS | apiOverdue=true labels=3 |
| member notifications badge and panel show assignment events | PASS | badge=3 unread=3 titles=New task: Flow: overdue fixture \| New task: Flow: blocked fixture \| New task: Flow: prepare audit packet |
| lead posts a team announcement in the browser | PASS | title=Flow announcement 5628296 |
| admin adds a person in the browser | PASS | username=flow_people_5628296 teamSelectIdPresent=false |
| viewer board is read-only (no create, no status select) | PASS | newTask=0 badge=1 cardSelects=0 |
| member direct /overview shows a permission error instead of redirect | PASS | you do not have permission to do that |
| member direct /people is redirected to member home | PASS | url=/week |
| lead direct /overview shows a permission error instead of redirect | PASS | you do not have permission to do that |
| production page load measured without compression | PASS | login=485353B app=490461B assets=5 |

## Observations
```json
[
  {
    "people": [
      "admin#1",
      "intern#4",
      "lead#2",
      "member#3",
      "ops#5",
      "viewer#6"
    ],
    "teams": {
      "Development": 1,
      "Interns": 2,
      "Operations": 3
    }
  },
  {
    "forcedPassword": {
      "sidebarVisible": true,
      "navLinkCount": 0,
      "notice": "Your account uses a temporary password. Choose a new one to continue."
    }
  },
  {
    "emptyWeek": {
      "cardCount": 2,
      "firstCard": "This week Nothing assigned this week. Enjoy the calm.",
      "secondCard": "Carried over from earlier weeks Nothing assigned this week. Enjoy the calm."
    }
  },
  {
    "memberUnreadBadgeAfterAssignment": "1"
  },
  {
    "peopleDeleteButtons": 0,
    "peopleTeamSelectHasId": false
  }
]
```

## Console errors
```json
[
  {
    "text": "Failed to load resource: the server responded with a status of 401 (Unauthorized)"
  },
  {
    "text": "Failed to load resource: the server responded with a status of 401 (Unauthorized)"
  },
  {
    "text": "Failed to load resource: the server responded with a status of 401 (Unauthorized)"
  },
  {
    "text": "Failed to load resource: the server responded with a status of 401 (Unauthorized)"
  },
  {
    "text": "Failed to load resource: the server responded with a status of 403 (Forbidden)"
  },
  {
    "text": "Failed to load resource: the server responded with a status of 401 (Unauthorized)"
  },
  {
    "text": "Failed to load resource: the server responded with a status of 401 (Unauthorized)"
  },
  {
    "text": "Failed to load resource: the server responded with a status of 401 (Unauthorized)"
  },
  {
    "text": "Failed to load resource: the server responded with a status of 401 (Unauthorized)"
  },
  {
    "text": "Failed to load resource: the server responded with a status of 401 (Unauthorized)"
  },
  {
    "text": "Failed to load resource: the server responded with a status of 401 (Unauthorized)"
  },
  {
    "text": "Failed to load resource: the server responded with a status of 401 (Unauthorized)"
  },
  {
    "text": "Failed to load resource: the server responded with a status of 401 (Unauthorized)"
  },
  {
    "text": "Failed to load resource: the server responded with a status of 401 (Unauthorized)"
  },
  {
    "text": "Failed to load resource: the server responded with a status of 401 (Unauthorized)"
  },
  {
    "text": "Failed to load resource: the server responded with a status of 403 (Forbidden)"
  },
  {
    "text": "Failed to load resource: the server responded with a status of 401 (Unauthorized)"
  },
  {
    "text": "Failed to load resource: the server responded with a status of 403 (Forbidden)"
  },
  {
    "text": "Failed to load resource: the server responded with a status of 401 (Unauthorized)"
  },
  {
    "text": "Failed to load resource: the server responded with a status of 401 (Unauthorized)"
  }
]
```