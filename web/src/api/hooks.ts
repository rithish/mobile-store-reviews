import {
  keepPreviousData,
  useMutation,
  useQuery,
  useQueryClient,
  type UseQueryResult,
} from '@tanstack/react-query';
import { request } from './client';
import type {
  Labels,
  MetricsResponse,
  Overview,
  ReportDetail,
  ReportsResponse,
  ReviewsResponse,
  Source,
  SyncStatus,
  TrendStatus,
  TrendsResponse,
} from './types';

const POLL_MS = 45_000;

export interface ReviewQuery {
  store: string;
  type: string;
  themes: string[];
  limit: number;
  offset: number;
}

function reviewSearchParams(q: ReviewQuery): string {
  const params = new URLSearchParams();
  if (q.store) params.set('store', q.store);
  if (q.type) params.set('type', q.type);
  // The backend accepts a comma-separated theme list with OR semantics.
  if (q.themes.length > 0) params.set('theme', q.themes.join(','));
  params.set('limit', String(q.limit));
  params.set('offset', String(q.offset));
  return params.toString();
}

export function useOverview(): UseQueryResult<Overview> {
  return useQuery({
    queryKey: ['overview'],
    queryFn: () => request<Overview>('/api/overview'),
    refetchInterval: POLL_MS,
  });
}

export function useReviews(q: ReviewQuery): UseQueryResult<ReviewsResponse> {
  return useQuery({
    queryKey: ['reviews', q],
    queryFn: () => request<ReviewsResponse>(`/api/reviews?${reviewSearchParams(q)}`),
    placeholderData: keepPreviousData,
  });
}

export function useLabels(): UseQueryResult<Labels> {
  return useQuery({
    queryKey: ['labels'],
    queryFn: () => request<Labels>('/api/labels'),
    staleTime: Infinity,
  });
}

export function useTrends(status: TrendStatus): UseQueryResult<TrendsResponse> {
  return useQuery({
    queryKey: ['trends', status],
    queryFn: () => request<TrendsResponse>(`/api/trends?status=${status}`),
    // Only the active set is polled; resolved trends do not change on their own.
    refetchInterval: status === 'active' ? POLL_MS : false,
  });
}

export function useMetrics(dimension: string): UseQueryResult<MetricsResponse> {
  return useQuery({
    queryKey: ['metrics', dimension],
    queryFn: () => request<MetricsResponse>(`/api/metrics/daily?dimension=${dimension}`),
  });
}

export function useReports(): UseQueryResult<ReportsResponse> {
  return useQuery({
    queryKey: ['reports'],
    queryFn: () => request<ReportsResponse>('/api/reports'),
  });
}

export function useReport(id: number | null): UseQueryResult<ReportDetail> {
  return useQuery({
    queryKey: ['report', id],
    queryFn: () => request<ReportDetail>(`/api/reports/${id}`),
    enabled: id !== null,
  });
}

export function useSource(): UseQueryResult<Source> {
  return useQuery({
    queryKey: ['source'],
    queryFn: () => request<Source>('/api/source'),
    staleTime: Infinity,
  });
}

export function useSyncStatus(): UseQueryResult<SyncStatus> {
  return useQuery({
    queryKey: ['sync-status'],
    queryFn: () => request<SyncStatus>('/api/sync-status'),
    refetchInterval: POLL_MS,
  });
}

export interface CorrectTagsInput {
  id: number;
  type: string;
  themes: string[];
}

/**
 * Writes human ground truth. Optimistically marks the review as human-tagged
 * and rolls the cache back if the request fails.
 */
export function useCorrectTags() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: ({ id, type, themes }: CorrectTagsInput) =>
      request<{ status: string }>(`/api/reviews/${id}/tags`, {
        method: 'PUT',
        body: JSON.stringify({ type, themes }),
      }),

    onMutate: async ({ id, type, themes }) => {
      await queryClient.cancelQueries({ queryKey: ['reviews'] });
      const snapshot = queryClient.getQueriesData<ReviewsResponse>({ queryKey: ['reviews'] });

      queryClient.setQueriesData<ReviewsResponse>({ queryKey: ['reviews'] }, (old) =>
        old === undefined
          ? old
          : {
              ...old,
              reviews: old.reviews.map((r) =>
                r.id === id
                  ? { ...r, type: type as typeof r.type, themes, type_source: 'human' as const }
                  : r,
              ),
            },
      );

      return { snapshot };
    },

    onError: (_error, _input, context) => {
      for (const [key, data] of context?.snapshot ?? []) {
        queryClient.setQueryData(key, data);
      }
    },

    onSettled: () => {
      void queryClient.invalidateQueries({ queryKey: ['reviews'] });
    },
  });
}
