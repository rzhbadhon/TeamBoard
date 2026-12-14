import { ComingSoon, PageHeader } from '../components/Page'
import { strings } from '../i18n/strings'

export function OverviewPage() {
  return (
    <div className="page">
      <PageHeader title={strings.pages.overview.title} subtitle={strings.pages.overview.subtitle} />
      <ComingSoon
        phase="Phase 3"
        title={strings.pages.overview.title}
        description={strings.pages.overview.comingSoon}
      />
    </div>
  )
}
