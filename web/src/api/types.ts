export type StoreName = 'google_play' | 'app_store';
export type ReviewType = 'bug' | 'feature' | 'issue' | 'other';
// '' means the review carries no type tag at all.
export type TypeSource = 'human' | 'llm' | 'rule' | '';
export type Severity = 'low' | 'medium' | 'high';
export type TrendStatus = 'active' | 'resolved';

export interface Review {
  id: number;
  store: StoreName;
  rating: 1 | 2 | 3 | 4 | 5;
  title: string;
  body: string;
  created_at: string;
  app_version: string;
  country: string;
  type: ReviewType;
  type_source: TypeSource;
  themes: string[];
}

export interface ReviewsResponse {
  reviews: Review[];
  total: number;
}

export interface Overview {
  total_reviews: number;
  avg_rating: number;
  active_spikes: number;
  reviews_last_7d: number;
}

export interface DailyMetric {
  day: string;
  dimension: string;
  label: string;
  review_count: number;
  avg_rating: number;
}

export interface MetricsResponse {
  metrics: DailyMetric[];
}

export interface Trend {
  id: number;
  dimension: 'type' | 'theme';
  label: string;
  window_days: number;
  baseline_days: number;
  baseline_value: number;
  current_value: number;
  pct_change: number;
  z_score: number;
  severity: Severity;
  status: TrendStatus;
  first_detected_at: string;
  last_seen_at: string;
  resolved_at?: string;
}

export interface TrendsResponse {
  trends: Trend[];
}

export interface ReportSummary {
  id: number;
  period_start: string;
  period_end: string;
  title: string;
  created_at: string;
}

export interface ReportsResponse {
  reports: ReportSummary[];
}

export interface ReportDetail extends ReportSummary {
  html_body: string;
  csv_body: string;
}

export interface Labels {
  types: string[];
  themes: string[];
}

export interface Source {
  app_name: string;
  google_play_package: string;
  app_store_slug: string;
  app_store_id: string;
  app_store_country: string;
}

export interface SyncStatus {
  source: string;
  finished_at: string;
  status: string;
}
