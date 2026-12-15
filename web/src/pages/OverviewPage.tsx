import { useCallback, useEffect, useMemo, useState } from 'react'
import { useNavigate } from 'react-router-dom'

import { apiRequest } from '../api/client'
import type { Dashboard, PeopleResponse, Task, TasksResponse, User } from '../api/types'
import { useAuth } from '../auth/context'
import { AnnouncementsPanel } from '../components/AnnouncementsPanel'
import { Icon } from '../components/Icon'
import { TaskDetailsPanel } from '../components/TaskDetailsPanel'
import { Avatar } from '../components/ui/Avatar'
import { Badge, StatusChip } from '../components/ui/Badge'
import { Button } from '../components/ui/Button'
import { Card } from '../components/ui/Card'
import { MiniBars, MiniProgress, StackedBarChart } from '../components/ui/Charts'
import { EmptyState, ErrorLine, LoadingLine } from '../components/ui/EmptyState'
import { List, ListRow } from '../components/ui/ListRow'
import { SearchField } from '../components/ui/SearchField'
import { StatCard } from '../components/ui/StatCard'
import { DataTable, type Column } from '../components/ui/Table'
import { strings } from '../i18n/strings'
import {
  formatShortDate,
  startOfWeek,
  todayString,
  weekDays,
  weekLabel,
  weekOptions,
} from '../lib/tasks'

function message(err: unknown): string {
  return err instanceof Error ? err.message : strings.common.genericError
}

interface MemberRow {
  id: number
  name: string
  team: string
  open: number
  done: number
  overdue: number
}

/** Viewer/admin home: four numbers, weekly progress, attention, people. */
export function OverviewPage() {
  const { meta } = useAuth()
  const navigate = useNavigate()
  const [weekDate, setWeekDate] = useState(todayString())
  const [data, setData] = useState<Dashboard | null>(null)
  const [tasks, setTasks] = useState<Task[]>([])
  const [people, setPeople] = useState<User[]>([])
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState<string | null>(null)
  const [openTask, setOpenTask] = useState<number | null>(null)
  const [memberQuery, setMemberQuery] = useState('')
  const [teamFilter, setTeamFilter] = useState('')

  const weekStart = data?.week_start ?? startOfWeek(weekDate, meta?.week_start ?? 'sunday')

  const load = useCallback(async () => {
    setLoading(true)
    setError(null)
    try {
      const [dashboard, taskRes, peopleRes] = await Promise.all([
        apiRequest<Dashboard>(`/dashboard?week=${weekDate}`),
        apiRequest<TasksResponse>(`/tasks?week=${weekDate}`),
        apiRequest<PeopleResponse>('/people'),
      ])
      setData(dashboard)
      setTasks(taskRes.tasks)
      setPeople(peopleRes.people)
    } catch (err) {
      setError(message(err))
    } finally {
      setLoading(false)
    }
  }, [weekDate])

  useEffect(() => {
    void load()
  }, [load])

  const days = weekDays(weekStart)
  const perDay = useMemo(() => {
    const doing: number[] = days.map(() => 0)
    const blocked: number[] = days.map(() => 0)
    for (const task of tasks) {
      if (!task.due_date) continue
      const index = days.indexOf(task.due_date.slice(0, 10))
      if (index < 0) continue
      if (task.status === 'doing' || task.status === 'review') doing[index] += 1
      if (task.status === 'blocked') blocked[index] += 1
    }
    return { doing, blocked }
  }, [days, tasks])

  const total = data ? data.teams.reduce((sum, team) => sum + team.total, 0) : 0
  const pct = (value: number) => (total > 0 ? `${Math.round((value / total) * 100)}%` : '0%')

  const members = useMemo<MemberRow[]>(() => {
    const byPerson = new Map<number, MemberRow>()
    for (const person of people) {
      byPerson.set(person.id, {
        id: person.id,
        name: person.display_name,
        team: person.team_name || '–',
        open: 0,
        done: 0,
        overdue: 0,
      })
    }
    for (const task of tasks) {
      const row = byPerson.get(task.assignee_id)
      if (!row) continue
      if (task.status === 'done') row.done += 1
      else row.open += 1
      if (task.overdue) row.overdue += 1
    }
    return Array.from(byPerson.values())
      .filter((row) => row.open + row.done > 0 || people.length <= 12)
      .filter((row) => (teamFilter ? row.team === teamFilter : true))
      .filter((row) => (memberQuery ? row.name.toLowerCase().includes(memberQuery.toLowerCase()) : true))
      .sort((a, b) => b.open - a.open)
  }, [memberQuery, people, tasks, teamFilter])

  const teamNames = data?.teams.map((team) => team.team_name) ?? []

  const memberColumns: Column<MemberRow>[] = [
    {
      key: 'name',
      header: strings.dashboard.members,
      render: (row) => (
        <span className="cell-person">
          <Avatar name={row.name} size={32} />
          {row.name}
        </span>
      ),
    },
    { key: 'team', header: strings.dashboard.team, render: (row) => <span className="muted">{row.team}</span>, hideOnMobile: true },
    { key: 'open', header: strings.dashboard.openTasks, render: (row) => row.open, align: 'right' },
    { key: 'done', header: strings.dashboard.doneThisWeek, render: (row) => row.done, align: 'right', hideOnMobile: true },
    {
      key: 'overdue',
      header: strings.dashboard.overdue,
      align: 'right',
      render: (row) =>
        row.overdue > 0 ? <Badge tone="red">{row.overdue}</Badge> : <span className="muted">0</span>,
    },
  ]

  const openBucket = (bucket: string) =>
    navigate(`/board?week=${weekStart}&bucket=${bucket}`)

  return (
    <div className="overview">
      <header className="page-header">
        <div>
          <h1 className="page-title">{strings.pages.overview.title}</h1>
          <p className="page-subtitle">
            {strings.dashboard.weekOf} {weekLabel(weekStart)}
          </p>
        </div>
        <div className="page-actions">
          <select
            className="week-switcher-select"
            aria-label={strings.dashboard.weekOf}
            value={weekStart}
            onChange={(event) => setWeekDate(event.target.value)}
          >
            {weekOptions(weekStart).map((option) => (
              <option key={option} value={option}>
                {weekLabel(option)}
              </option>
            ))}
          </select>
        </div>
      </header>

      {error ? <ErrorLine message={error} /> : null}
      {loading && !data ? <LoadingLine /> : null}

      {data ? (
        <>
          <div className="overview-stats">
            <StatCard
              label={strings.buckets.done}
              value={data.totals.done}
              tone="green"
              icon={<Icon name="circle-check" size={20} />}
              info={strings.dashboard.doneThisWeek}
              trend={pct(data.totals.done)}
              footer={strings.dashboard.doneOfTotal(data.totals.done, total)}
              visual={
                <MiniProgress
                  value={data.totals.done}
                  max={Math.max(1, total)}
                  tone="green"
                  label={strings.buckets.done}
                />
              }
              onDetails={() => openBucket('done')}
              detailsLabel={strings.common.seeDetails}
            />
            <StatCard
              label={strings.buckets.in_progress}
              value={data.totals.in_progress}
              tone="blue"
              icon={<Icon name="activity" size={20} />}
              info={strings.buckets.in_progress}
              trend={pct(data.totals.in_progress)}
              footer={strings.dashboard.openCount(data.totals.in_progress)}
              visual={<MiniBars values={perDay.doing} tone="blue" label={strings.buckets.in_progress} />}
              onDetails={() => openBucket('in_progress')}
              detailsLabel={strings.common.seeDetails}
            />
            <StatCard
              label={strings.buckets.blocked}
              value={data.totals.blocked}
              tone="amber"
              icon={<Icon name="alert-circle" size={20} />}
              info={strings.buckets.blocked}
              trend={pct(data.totals.blocked)}
              footer={strings.dashboard.needsAttentionReason}
              visual={<MiniBars values={perDay.blocked} tone="amber" label={strings.buckets.blocked} />}
              onDetails={() => openBucket('blocked')}
              detailsLabel={strings.common.seeDetails}
            />
            <StatCard
              label={strings.buckets.overdue}
              value={data.totals.overdue}
              tone="red"
              icon={<Icon name="clock" size={20} />}
              info={strings.buckets.overdue}
              trend={pct(data.totals.overdue)}
              footer={strings.dashboard.overdue}
              visual={
                <MiniProgress
                  value={data.totals.overdue}
                  max={Math.max(1, total)}
                  tone="red"
                  label={strings.buckets.overdue}
                />
              }
              onDetails={() => openBucket('overdue')}
              detailsLabel={strings.common.seeDetails}
            />
          </div>

          <div className="overview-row">
            <Card
              title={strings.dashboard.weeklyProgress}
              info={strings.dashboard.weeklyProgress}
              action={
                <div className="legend-row">
                  <span className="legend-pill">
                    <span className="legend-swatch legend-swatch-done" />
                    {strings.dashboard.legendDone}
                  </span>
                  <span className="legend-pill">
                    <span className="legend-swatch legend-swatch-doing" />
                    {strings.dashboard.legendDoing}
                  </span>
                  <span className="legend-pill">
                    <span className="legend-swatch legend-swatch-blocked" />
                    {strings.dashboard.legendBlocked}
                  </span>
                </div>
              }
            >
              {data.teams.length === 0 ? (
                <EmptyState
                  icon={<Icon name="board" size={22} />}
                  message={strings.dashboard.noTasks}
                  tone="grey"
                />
              ) : (
                <StackedBarChart
                  label={strings.dashboard.weeklyProgress}
                  rows={data.teams.map((team) => ({
                    key: String(team.team_id),
                    label: team.team_name,
                    done: team.done,
                    inProgress: team.in_progress,
                    blocked: team.blocked,
                  }))}
                />
              )}
            </Card>

            <Card
              title={strings.dashboard.needsAttention}
              info={strings.dashboard.needsAttentionReason}
              action={
                <Button size="sm" variant="secondary" onClick={() => openBucket('blocked')}>
                  {strings.common.seeAll}
                </Button>
              }
            >
              {data.needs_attention.length === 0 ? (
                <EmptyState
                  icon={<Icon name="circle-check" size={22} />}
                  message={strings.dashboard.noAttention}
                />
              ) : (
                <List className="scroll-cap">
                  {data.needs_attention.slice(0, 4).map((task) => (
                    <ListRow
                      key={task.id}
                      name={task.assignee_name}
                      title={task.title}
                      meta={
                        task.status === 'blocked' && task.blocked_reason
                          ? task.blocked_reason
                          : task.due_date
                            ? `${strings.buckets.overdue} · ${formatShortDate(task.due_date)}`
                            : strings.dashboard.needsAttentionReason
                      }
                      onClick={() => setOpenTask(task.id)}
                      trailing={<StatusChip status={task.status} overdue={task.overdue} />}
                    />
                  ))}
                </List>
              )}
            </Card>
          </div>

          <div className="overview-row overview-row-reverse">
            <AnnouncementsPanel />

            <Card
              title={strings.dashboard.teamMembers}
              action={
                <div className="board-filters">
                  <SearchField
                    value={memberQuery}
                    onChange={(event) => setMemberQuery(event.target.value)}
                    onClear={() => setMemberQuery('')}
                    placeholder={strings.search.label}
                    label={strings.search.label}
                  />
                  {teamNames.length > 0 ? (
                    <select
                      className="filter-select"
                      aria-label={strings.dashboard.team}
                      value={teamFilter}
                      onChange={(event) => setTeamFilter(event.target.value)}
                    >
                      <option value="">{strings.board.allTeams}</option>
                      {teamNames.map((name) => (
                        <option key={name} value={name}>
                          {name}
                        </option>
                      ))}
                    </select>
                  ) : null}
                </div>
              }
            >
              <div className="scroll-cap">
              <DataTable
                label={strings.dashboard.teamMembers}
                columns={memberColumns}
                rows={members}
                rowKey={(row) => row.id}
                empty={<EmptyState icon={<Icon name="users" size={22} />} message={strings.people.empty} />}
              />
              </div>
            </Card>
          </div>
        </>
      ) : null}

      {openTask !== null ? (
        <TaskDetailsPanel taskId={openTask} onClose={() => setOpenTask(null)} onChanged={() => void load()} />
      ) : null}
    </div>
  )
}
