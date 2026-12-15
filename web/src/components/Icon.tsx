import type { SVGProps } from 'react'
import {
  Activity,
  AlertCircle,
  ArrowRight,
  Bell,
  Calendar,
  Check,
  CheckCircle,
  ChevronDown,
  ChevronLeft,
  ChevronRight,
  ChevronsLeft,
  ChevronsRight,
  CircleCheck,
  Clock,
  Download,
  Edit2,
  FileText,
  HelpCircle,
  Home,
  Image as ImageIcon,
  Kanban,
  Key,
  LayoutList,
  Lock,
  LogOut,
  Menu,
  MoreHorizontal,
  Paperclip,
  Pin,
  Plus,
  Search,
  Shield,
  Star,
  Tag,
  Trash2,
  Upload,
  User,
  Users,
  X,
} from 'lucide-react'

export type IconName =
  | 'activity'
  | 'alert-circle'
  | 'arrow-right'
  | 'bell'
  | 'board'
  | 'calendar'
  | 'check'
  | 'check-circle'
  | 'chevron-down'
  | 'chevron-left'
  | 'chevron-right'
  | 'chevrons-left'
  | 'chevrons-right'
  | 'circle-check'
  | 'clock'
  | 'close'
  | 'download'
  | 'edit'
  | 'file-text'
  | 'help-circle'
  | 'home'
  | 'image'
  | 'kanban'
  | 'key'
  | 'lock'
  | 'logout'
  | 'menu'
  | 'more'
  | 'paperclip'
  | 'pin'
  | 'plus'
  | 'search'
  | 'shield'
  | 'star'
  | 'tag'
  | 'trash'
  | 'upload'
  | 'user'
  | 'users'

const ICONS: Record<IconName, React.ElementType> = {
  activity: Activity,
  'alert-circle': AlertCircle,
  'arrow-right': ArrowRight,
  bell: Bell,
  board: LayoutList,
  calendar: Calendar,
  check: Check,
  'check-circle': CheckCircle,
  'chevron-down': ChevronDown,
  'chevron-left': ChevronLeft,
  'chevron-right': ChevronRight,
  'chevrons-left': ChevronsLeft,
  'chevrons-right': ChevronsRight,
  'circle-check': CircleCheck,
  clock: Clock,
  close: X,
  download: Download,
  edit: Edit2,
  'file-text': FileText,
  'help-circle': HelpCircle,
  home: Home,
  image: ImageIcon,
  kanban: Kanban,
  key: Key,
  lock: Lock,
  logout: LogOut,
  menu: Menu,
  more: MoreHorizontal,
  paperclip: Paperclip,
  pin: Pin,
  plus: Plus,
  search: Search,
  shield: Shield,
  star: Star,
  tag: Tag,
  trash: Trash2,
  upload: Upload,
  user: User,
  users: Users,
}

/** The only icon set in the app: lucide, 18px, stroke 1.75. */
export function Icon({
  name,
  size = 18,
  className = '',
  ...props
}: { name: IconName; size?: number; className?: string } & SVGProps<SVGSVGElement>) {
  const Comp = ICONS[name]
  if (!Comp) return null
  return <Comp size={size} strokeWidth={1.75} className={className} {...props} />
}
