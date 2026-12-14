import { ComingSoon, PageHeader } from '../components/Page'
import { strings } from '../i18n/strings'

export function MyWeekPage() {
  return (
    <div className="page">
      <PageHeader title={strings.pages.myWeek.title} subtitle={strings.pages.myWeek.subtitle} />
      <ComingSoon
        phase="Phase 2"
        title={strings.pages.myWeek.title}
        description={strings.pages.myWeek.comingSoon}
      />
    </div>
  )
}
