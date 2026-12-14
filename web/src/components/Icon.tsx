import type { SVGProps } from 'react'
import {
  Bell,
  Kanban,
  Home,
  User,
  Users,
  LayoutList,
  CheckCircle,
  X,
  ArrowRight,
  Plus,
  Edit2,
  Trash2,
  Clock,
  Pin,
  Lock,
  LogOut,
  Mail,
  Calendar,
  Tag,
  Shield,
  Activity,
  MoreHorizontal,
  Check,
  ChevronDown,
  Search,
  Download,
  Upload,
  Image as ImageIcon,
  FileText,
  HelpCircle,
  AlertCircle,
  Menu,
} from 'lucide-react'

export type IconName =
  | 'menu'
  | 'kanban'
  | 'home'
  | 'user'
  | 'users'
  | 'board'
  | 'bell'
  | 'check-circle'
  | 'close'
  | 'arrow-right'
  | 'plus'
  | 'edit'
  | 'trash'
  | 'clock'
  | 'pin'
  | 'lock'
  | 'logout'
  | 'mail'
  | 'calendar'
  | 'tag'
  | 'shield'
  | 'activity'
  | 'more'
  | 'check'
  | 'chevron-down'
  | 'search'
  | 'download'
  | 'upload'
  | 'image'
  | 'file-text'
  | 'help-circle'
  | 'alert-circle'

const ICONS: Record<IconName, React.ElementType> = {
  menu: Menu,
  kanban: Kanban,
  home: Home,
  user: User,
  users: Users,
  board: LayoutList,
  bell: Bell,
  'check-circle': CheckCircle,
  close: X,
  'arrow-right': ArrowRight,
  plus: Plus,
  edit: Edit2,
  trash: Trash2,
  clock: Clock,
  pin: Pin,
  lock: Lock,
  logout: LogOut,
  mail: Mail,
  calendar: Calendar,
  tag: Tag,
  shield: Shield,
  activity: Activity,
  more: MoreHorizontal,
  check: Check,
  'chevron-down': ChevronDown,
  search: Search,
  download: Download,
  upload: Upload,
  image: ImageIcon,
  'file-text': FileText,
  'help-circle': HelpCircle,
  'alert-circle': AlertCircle,
}

export function Icon({
  name,
  size = 18,
  className = '',
  ...props
}: { name: IconName; size?: number; className?: string } & SVGProps<SVGSVGElement>) {
  const Comp = ICONS[name]
  if (!Comp) return null

  return (
    <Comp
      size={size}
      className={className}
      {...props}
    />
  )
}
