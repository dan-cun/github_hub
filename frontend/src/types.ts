import type {models} from '../wailsjs/go/models';

export type Repo = models.Repo;
export type Activity = models.Activity;
export type TrackedItem = models.TrackedItem;
export type ProjectItem = models.ProjectItem;
export type Bootstrap = models.Bootstrap;
export type Section = models.Section;
export type AuthInfo = models.AuthInfo;
export type HeatmapData = models.HeatmapData;
export type HeatmapDay = models.HeatmapDay;
export type DailyRecord = models.DailyRecord;
export type DailyGroup = models.DailyGroup;
export type DateCount = models.DateCount;
export type SyncStatus = models.SyncStatus;
export type Contributor = models.Contributor;
export type ContributorRepo = models.ContributorRepo;
export type ContributorRanking = models.ContributorRanking;

export interface SyncProgress {
  phase: string;
  message: string;
  current: number;
  total: number;
  done: boolean;
  error?: string;
}

export type Dimension = 'all' | 'commits' | 'prIssue';
