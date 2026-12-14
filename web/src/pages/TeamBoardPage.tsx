import { ComingSoon, PageHeader } from '../components/Page'
import { strings } from '../i18n/strings'

export function TeamBoardPage() {
  return (
    <div className="page">
      <PageHeader title={strings.pages.board.title} subtitle={strings.pages.board.subtitle} />
      <ComingSoon
        phase="Phase 2"
        title={strings.pages.board.title}
        description={strings.pages.board.comingSoon}
      />
    </div>
  )
}
