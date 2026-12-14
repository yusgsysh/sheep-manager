// Shared API types. Keep in sync with backend/internal/api/types.go.

export type Sex = "male" | "female" | "unknown";
export type SheepStatus = "active" | "sold" | "deceased" | "culled";
export type BreedingStatus =
  | "pending_confirmation"
  | "confirmed"
  | "not_pregnant"
  | "birthed"
  | "cancelled";
export type Bucket = "overdue" | "today" | "upcoming" | "later";
export type LambOutcome = "live" | "stillborn";

export interface User {
  id: string;
  username: string;
  created_at: string;
}

export interface Session {
  id: string;
  device_name?: string;
  user_agent?: string;
  ip_address?: string;
  created_at: string;
  last_used_at: string;
  expires_at: string;
  revoked_at?: string;
  current: boolean;
}

export interface AuthResponse {
  access_token: string;
  token_type: string;
  expires_in: number;
  user: User;
  session: Session;
  server_time: string;
}

export interface Page<T> {
  items: T[];
  total: number;
  limit: number;
  offset: number;
}

export interface SheepRef {
  id: string;
  sheep_code: string;
  name?: string;
  sex: Sex;
  status: SheepStatus;
  photo_id: string | null;
}

export interface BreedingSummary {
  id: string;
  sheep_id: string;
  mating_date: string;
  gestation_days: number;
  calculated_due_date: string;
  due_date: string;
  due_date_adjusted: boolean;
  confirmed_at?: string;
  status: BreedingStatus;
  notes?: string;
  created_at: string;
  updated_at: string;
  days_until: number;
  bucket: Bucket;
  sheep?: SheepRef;
}

export interface DueDateChange {
  old_due_date: string;
  new_due_date: string;
  reason?: string;
  changed_at: string;
}

export interface BirthSummary {
  id: string;
  breeding_record_id: string;
  sheep_id: string;
  actual_birth_date: string;
  total_lambs: number;
  live_lambs: number;
  dead_lambs: number;
  notes?: string;
  created_at: string;
  updated_at: string;
  sheep?: SheepRef;
}

export interface BirthLamb {
  id: string;
  sex: Sex;
  outcome: LambOutcome;
  notes?: string;
  created_at: string;
  lamb_sheep?: SheepRef;
}

export interface BreedingDetail extends BreedingSummary {
  due_date_history: DueDateChange[];
  birth?: BirthSummary;
}

export interface BirthDetail extends BirthSummary {
  lambs: BirthLamb[];
}

export interface Photo {
  id: string;
  sheep_id: string;
  url: string;
  thumbnail_url: string;
  original_name?: string;
  mime_type: string;
  file_size: number;
  thumbnail_width?: number;
  thumbnail_height?: number;
  is_current: boolean;
  notes?: string;
  uploaded_at: string;
}

export interface StatusChange {
  previous_status: string;
  new_status: string;
  changed_at: string;
  notes?: string;
}

export interface Sheep {
  id: string;
  sheep_code: string;
  name?: string;
  sex: Sex;
  birth_date: string | null;
  status: SheepStatus;
  notes?: string;
  breed?: string;
  flock_id: string | null;
  batch_id: string | null;
  birth_weight_grams: number | null;
  current_weight_grams: number | null;
  created_at: string;
  updated_at: string;
  photo_id: string | null;
  active_breeding?: BreedingSummary;
}

export interface SheepDetail extends Sheep {
  photos: Photo[];
  breeding_records: BreedingSummary[];
  birth_records: BirthSummary[];
  status_history: StatusChange[];
}

export interface Reminder {
  breeding_id: string;
  sheep_id: string;
  sheep_code: string;
  name?: string;
  photo_id: string | null;
  mating_date: string;
  due_date: string;
  status: BreedingStatus;
  days_until: number;
}

export interface ReminderGroups {
  today: Reminder[];
  upcoming: Reminder[];
  overdue: Reminder[];
}

export interface DashboardCounts {
  active: number;
  male: number;
  female: number;
  unknown_sex: number;
  lambs: number;
  sold: number;
  deceased: number;
  culled: number;
  pending_breeding: number;
  confirmed_pregnant: number;
  due_today: number;
  due_upcoming: number;
  overdue: number;
  month_expected: number;
  month_births: number;
  total_births: number;
  total_lambs: number;
  total_live: number;
  total_dead: number;
  avg_lambs_per_birth: number;
}

export interface Settings {
  default_gestation_days: number;
  reminder_days_before: number;
  timezone: string;
}

export interface DashboardSummary {
  today: string;
  settings: Settings;
  counts: DashboardCounts;
  reminders: ReminderGroups;
  pending: Reminder[];
}

export interface CalendarEvent {
  type: "due_pending" | "due_confirmed" | "birth";
  id: string;
  sheep_id: string;
  sheep_code: string;
  name?: string;
  status?: BreedingStatus;
  date: string;
}

export interface CalendarMonth {
  month: string;
  days: Record<string, CalendarEvent[]>;
}

export interface AuditLog {
  id: string;
  action: string;
  entity_type: string;
  entity_id: string;
  old_values?: Record<string, unknown>;
  new_values?: Record<string, unknown>;
  created_at: string;
}

export interface ApiErrorBody {
  error: {
    code: string;
    message: string;
    fields?: Record<string, string>;
    details?: unknown;
  };
}

export type TransactionType = "expense" | "revenue";
export type TransactionStatus = "active" | "reversed" | "cancelled";
export type AccountingStatus = "pending" | "posted";
export type PaymentStatus = "paid" | "unpaid";
export type Recurrence = "one_time" | "monthly" | "quarterly" | "yearly";
export type ValuationEntryType =
  | "purchase"
  | "self_raised"
  | "cost_accumulation"
  | "manual_adjustment"
  | "write_off"
  | "reversal";

export interface CostCategory {
  id: string;
  code: string;
  name: string;
  kind: "direct" | "indirect";
  is_system: boolean;
  active: boolean;
  sort_order: number;
}

export interface RevenueCategory {
  id: string;
  code: string;
  name: string;
  is_system: boolean;
  active: boolean;
  sort_order: number;
}

export interface FlockRef {
  id: string;
  name: string;
}

export interface BatchRef {
  id: string;
  code: string;
  name: string;
  status: "active" | "closed";
}

export interface Flock {
  id: string;
  name: string;
  location?: string;
  notes?: string;
  active: boolean;
  sheep_count: number;
  created_at: string;
  updated_at: string;
}

export interface ProductionBatch {
  id: string;
  code: string;
  name: string;
  start_date: string;
  end_date: string | null;
  status: "active" | "closed";
  notes?: string;
  sheep_count: number;
  created_at: string;
  updated_at: string;
}

export interface CostAllocation {
  id: string;
  target_type: "sheep" | "flock" | "batch";
  sheep_id?: string;
  sheep_code?: string;
  flock_id?: string;
  flock_name?: string;
  batch_id?: string;
  batch_code?: string;
  amount: string;
  note?: string;
  created_at: string;
}

export interface EconomicTransaction {
  id: string;
  type: TransactionType;
  cost_category?: CostCategory;
  revenue_category?: RevenueCategory;
  amount: string;
  transaction_date: string;
  quantity: string;
  quantity_unit?: string;
  unit_price: string;
  description?: string;
  notes?: string;
  supplier?: string;
  buyer?: string;
  document_ref?: string;
  status: TransactionStatus;
  accounting_status: AccountingStatus;
  payment_status: PaymentStatus;
  payment_date?: string;
  recurrence: Recurrence;
  recurrence_group_id?: string;
  recurrence_end_date?: string;
  reversal_of_id?: string;
  reversed_at?: string;
  sheep?: SheepRef;
  flock?: FlockRef;
  batch?: BatchRef;
  allocations: CostAllocation[];
  source_type?: string;
  source_id?: string;
  created_at: string;
  updated_at: string;
}

export interface LivestockValuation {
  id: string;
  sheep_id: string;
  sheep?: SheepRef;
  valuation_date: string;
  entry_type: ValuationEntryType;
  amount: string;
  estimated_sale_value?: string;
  basis?: string;
  source_type?: string;
  source_id?: string;
  transaction_id?: string;
  created_at: string;
}

export interface AccountingPeriod {
  id: string;
  month: string;
  status: "open" | "closed";
  closed_at?: string;
  notes?: string;
  created_at: string;
  updated_at: string;
}

export interface SheepEconomics {
  sheep_id: string;
  sheep_code: string;
  status: SheepStatus;
  book_value: string;
  estimated_sale_value?: string;
  total_cost: string;
  total_revenue: string;
  net_profit: string;
  valuations: LivestockValuation[];
  transactions: EconomicTransaction[];
}

export interface EconomicsSummary {
  total_revenue: string;
  total_cost: string;
  direct_cost: string;
  indirect_cost: string;
  gross_profit: string;
  net_profit: string;
  gross_margin: string;
  net_margin: string;
  cost_per_sheep: string;
  revenue_per_sheep: string;
  cost_per_jin_gain: string | null;
  revenue_per_jin: string | null;
  feed_cost_ratio: string;
  cash_inflow: string;
  cash_outflow: string;
  active_sheep: number;
  total_sheep: number;
  total_gain_jin: string | null;
}

export interface CurrentAssetValue {
  active_sheep: number;
  book_value: string;
  estimated_sale_value: string;
}

export interface MonthlyEconomics {
  month: string;
  revenue: string;
  cost: string;
  direct_cost: string;
  indirect_cost: string;
  profit: string;
  net_margin: string;
  avg_cost_per_sheep: string;
  revenue_per_jin: string | null;
  avg_sale_price: string | null;
}

export interface CostCategoryBreakdown {
  category_id: string;
  code: string;
  name: string;
  kind: "direct" | "indirect";
  amount: string;
  percent: string;
}

export interface BatchProfitability {
  batch_id: string;
  code: string;
  name: string;
  status: "active" | "closed";
  start_date: string;
  end_date?: string;
  sheep_count: number;
  revenue: string;
  cost: string;
  profit: string;
  roi: string;
}

export interface FlockProfitability {
  flock_id: string;
  name: string;
  sheep_count: number;
  revenue: string;
  cost: string;
  profit: string;
  margin: string;
}

export interface EconomicsDashboard {
  from?: string;
  to?: string;
  summary: EconomicsSummary;
  current_assets: CurrentAssetValue;
  monthly: MonthlyEconomics[];
  cost_breakdown: CostCategoryBreakdown[];
  batches: BatchProfitability[];
  flocks: FlockProfitability[];
}

export interface CSVImportResult {
  imported: number;
  errors: string[];
}
