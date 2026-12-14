/**
 * Every user-facing string lives here so translations (Bengali first) can be
 * added later without touching components.
 */
export const strings = {
  app: {
    name: 'Teamboard',
    tagline: 'Simple weekly task management for small teams.',
    short: 'TB',
  },
  nav: {
    overview: 'Overview',
    board: 'Team board',
    myWeek: 'My week',
    people: 'People',
    teams: 'Teams',
    changePassword: 'Change password',
    logout: 'Log out',
    openMenu: 'Open menu',
    closeMenu: 'Close menu',
  },
  roles: {
    admin: 'Admin',
    lead: 'Lead',
    member: 'Member',
    viewer: 'Viewer',
  },
  common: {
    loading: 'Loading…',
    genericError: 'Something went wrong. Please try again.',
    retry: 'Try again',
    save: 'Save',
    saving: 'Saving…',
    cancel: 'Cancel',
    edit: 'Edit',
    close: 'Close',
    actions: 'Actions',
    status: 'Status',
    active: 'Active',
    disabled: 'Disabled',
    none: 'None',
    required: 'This field is required.',
  },
  login: {
    title: 'Sign in',
    subtitle: 'Use your Teamboard account.',
    username: 'Username',
    password: 'Password',
    submit: 'Sign in',
    submitting: 'Signing in…',
    missingFields: 'Enter your username and password.',
    footer: 'Self-hosted. Your team, your data.',
  },
  changePassword: {
    title: 'Change password',
    forced: 'Your account uses a temporary password. Choose a new one to continue.',
    current: 'Current password',
    next: 'New password',
    confirm: 'Confirm new password',
    submit: 'Update password',
    submitting: 'Updating…',
    mismatch: 'The new passwords do not match.',
    done: 'Password updated.',
    hint: 'At least 10 characters.',
  },
  pages: {
    overview: {
      title: 'Overview',
      subtitle: 'Progress across teams, at a glance.',
      comingSoon:
        'The overview dashboard arrives in Phase 3: totals for done, in progress, blocked and overdue tasks, progress per team, a "needs attention" list and announcements.',
    },
    board: {
      title: 'Team board',
      subtitle: 'To do, doing, blocked, review and done.',
      comingSoon:
        'The team board arrives in Phase 2: five columns with drag-and-drop, filters by person and week, and task creation.',
    },
    myWeek: {
      title: 'My week',
      subtitle: 'Your tasks for this week, plus anything overdue.',
      comingSoon:
        'My week arrives in Phase 2: your assigned tasks with one-click status changes and carry-over of unfinished work.',
    },
    people: {
      title: 'People',
      subtitle: 'Accounts, roles and teams.',
    },
    teams: {
      title: 'Teams',
      subtitle: 'Create and rename teams.',
    },
    notFound: {
      title: 'Page not found',
      subtitle: 'The page you were looking for does not exist.',
      back: 'Back to home',
    },
  },
  people: {
    add: 'Add person',
    addTitle: 'Add person',
    editTitle: 'Edit person',
    resetTitle: 'Reset password',
    resetHint: 'The person must change this temporary password on next login.',
    newPassword: 'Temporary password',
    reset: 'Reset password',
    resetting: 'Resetting…',
    disable: 'Disable',
    enable: 'Enable',
    disableConfirm: 'Disable this account? The person will be signed out and cannot log in.',
    enableConfirm: 'Enable this account again?',
    columns: {
      name: 'Name',
      username: 'Username',
      role: 'Role',
      team: 'Team',
      status: 'Status',
    },
    fields: {
      username: 'Username',
      usernameHint: '3-32 characters: a-z, 0-9, dot, underscore, hyphen.',
      displayName: 'Display name',
      password: 'Temporary password',
      passwordHint: 'At least 10 characters; the person changes it on first login.',
      role: 'Role',
      team: 'Team',
      teamPlaceholder: 'Choose a team',
    },
    created: 'Person added.',
    updated: 'Person updated.',
    empty: 'Nobody here yet. Add the first person.',
  },
  teams: {
    createTitle: 'New team',
    name: 'Team name',
    create: 'Create team',
    creating: 'Creating…',
    rename: 'Rename',
    renameTitle: 'Rename team',
    columns: {
      name: 'Name',
      members: 'People',
    },
    created: 'Team created.',
    renamed: 'Team renamed.',
    empty: 'No teams yet.',
  },
  errors: {
    forbidden: 'You do not have permission to view this page.',
    network: 'Cannot reach the server. Check your connection and try again.',
  },
} as const

export type Strings = typeof strings
