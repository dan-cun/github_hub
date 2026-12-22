export namespace models {
	
	export class Activity {
	    id: string;
	    repoFullName: string;
	    activityType: string;
	    occurredAt: string;
	    activityDate: string;
	    title: string;
	    summary: string;
	    refId: string;
	    additions: number;
	    deletions: number;
	    url: string;
	
	    static createFrom(source: any = {}) {
	        return new Activity(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.repoFullName = source["repoFullName"];
	        this.activityType = source["activityType"];
	        this.occurredAt = source["occurredAt"];
	        this.activityDate = source["activityDate"];
	        this.title = source["title"];
	        this.summary = source["summary"];
	        this.refId = source["refId"];
	        this.additions = source["additions"];
	        this.deletions = source["deletions"];
	        this.url = source["url"];
	    }
	}
	export class AuthInfo {
	    authenticated: boolean;
	    account: string;
	    scopes: string[];
	    scopesKnown: boolean;
	    hasProjectScope: boolean;
	    error?: string;
	
	    static createFrom(source: any = {}) {
	        return new AuthInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.authenticated = source["authenticated"];
	        this.account = source["account"];
	        this.scopes = source["scopes"];
	        this.scopesKnown = source["scopesKnown"];
	        this.hasProjectScope = source["hasProjectScope"];
	        this.error = source["error"];
	    }
	}
	export class Section {
	    title: string;
	    filters: string;
	
	    static createFrom(source: any = {}) {
	        return new Section(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.title = source["title"];
	        this.filters = source["filters"];
	    }
	}
	export class Repo {
	    fullName: string;
	    owner: string;
	    name: string;
	    defaultBranch: string;
	    colorTag: string;
	    enabled: boolean;
	    lastSyncedAt: string;
	    openPrs: number;
	    openIssues: number;
	
	    static createFrom(source: any = {}) {
	        return new Repo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.fullName = source["fullName"];
	        this.owner = source["owner"];
	        this.name = source["name"];
	        this.defaultBranch = source["defaultBranch"];
	        this.colorTag = source["colorTag"];
	        this.enabled = source["enabled"];
	        this.lastSyncedAt = source["lastSyncedAt"];
	        this.openPrs = source["openPrs"];
	        this.openIssues = source["openIssues"];
	    }
	}
	export class Bootstrap {
	    repos: Repo[];
	    prSections: Section[];
	    issuesSections: Section[];
	    refetchIntervalMinutes: number;
	    auth: AuthInfo;
	    configPath: string;
	    configFound: boolean;
	    lastSyncedAt: string;
	    projectScopeMissing: boolean;
	    dbPath: string;
	
	    static createFrom(source: any = {}) {
	        return new Bootstrap(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.repos = this.convertValues(source["repos"], Repo);
	        this.prSections = this.convertValues(source["prSections"], Section);
	        this.issuesSections = this.convertValues(source["issuesSections"], Section);
	        this.refetchIntervalMinutes = source["refetchIntervalMinutes"];
	        this.auth = this.convertValues(source["auth"], AuthInfo);
	        this.configPath = source["configPath"];
	        this.configFound = source["configFound"];
	        this.lastSyncedAt = source["lastSyncedAt"];
	        this.projectScopeMissing = source["projectScopeMissing"];
	        this.dbPath = source["dbPath"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class ContributorRepo {
	    repoFullName: string;
	    contributions: number;
	
	    static createFrom(source: any = {}) {
	        return new ContributorRepo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.repoFullName = source["repoFullName"];
	        this.contributions = source["contributions"];
	    }
	}
	export class Contributor {
	    key: string;
	    rank: number;
	    login: string;
	    name: string;
	    avatarUrl: string;
	    profileUrl: string;
	    contributions: number;
	    isAnonymous: boolean;
	    role?: string;
	    repoFullName?: string;
	    repoBreakdowns?: ContributorRepo[];
	
	    static createFrom(source: any = {}) {
	        return new Contributor(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.key = source["key"];
	        this.rank = source["rank"];
	        this.login = source["login"];
	        this.name = source["name"];
	        this.avatarUrl = source["avatarUrl"];
	        this.profileUrl = source["profileUrl"];
	        this.contributions = source["contributions"];
	        this.isAnonymous = source["isAnonymous"];
	        this.role = source["role"];
	        this.repoFullName = source["repoFullName"];
	        this.repoBreakdowns = this.convertValues(source["repoBreakdowns"], ContributorRepo);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class ContributorRepoRanking {
	    repoFullName: string;
	    totalContributors: number;
	    totalContributions: number;
	    syncedAt: string;
	    viewerRank: number;
	    items: Contributor[];
	
	    static createFrom(source: any = {}) {
	        return new ContributorRepoRanking(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.repoFullName = source["repoFullName"];
	        this.totalContributors = source["totalContributors"];
	        this.totalContributions = source["totalContributions"];
	        this.syncedAt = source["syncedAt"];
	        this.viewerRank = source["viewerRank"];
	        this.items = this.convertValues(source["items"], Contributor);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class ContributorRanking {
	    scope: string;
	    totalContributors: number;
	    totalContributions: number;
	    syncedAt: string;
	    viewer: string;
	    viewerRank: number;
	    items: Contributor[];
	    groups?: ContributorRepoRanking[];
	
	    static createFrom(source: any = {}) {
	        return new ContributorRanking(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.scope = source["scope"];
	        this.totalContributors = source["totalContributors"];
	        this.totalContributions = source["totalContributions"];
	        this.syncedAt = source["syncedAt"];
	        this.viewer = source["viewer"];
	        this.viewerRank = source["viewerRank"];
	        this.items = this.convertValues(source["items"], Contributor);
	        this.groups = this.convertValues(source["groups"], ContributorRepoRanking);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	
	
	export class DailyGroup {
	    repoFullName: string;
	    count: number;
	    firstTime: string;
	    lastTime: string;
	    activities: Activity[];
	
	    static createFrom(source: any = {}) {
	        return new DailyGroup(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.repoFullName = source["repoFullName"];
	        this.count = source["count"];
	        this.firstTime = source["firstTime"];
	        this.lastTime = source["lastTime"];
	        this.activities = this.convertValues(source["activities"], Activity);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class DailyRecord {
	    date: string;
	    totalCount: number;
	    groups: DailyGroup[];
	
	    static createFrom(source: any = {}) {
	        return new DailyRecord(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.date = source["date"];
	        this.totalCount = source["totalCount"];
	        this.groups = this.convertValues(source["groups"], DailyGroup);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class DateCount {
	    date: string;
	    count: number;
	
	    static createFrom(source: any = {}) {
	        return new DateCount(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.date = source["date"];
	        this.count = source["count"];
	    }
	}
	export class HeatmapDay {
	    date: string;
	    count: number;
	    commits: number;
	    prIssue: number;
	    level: number;
	    lastTime: string;
	
	    static createFrom(source: any = {}) {
	        return new HeatmapDay(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.date = source["date"];
	        this.count = source["count"];
	        this.commits = source["commits"];
	        this.prIssue = source["prIssue"];
	        this.level = source["level"];
	        this.lastTime = source["lastTime"];
	    }
	}
	export class HeatmapData {
	    year: number;
	    total: number;
	    activeDays: number;
	    days: HeatmapDay[];
	
	    static createFrom(source: any = {}) {
	        return new HeatmapData(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.year = source["year"];
	        this.total = source["total"];
	        this.activeDays = source["activeDays"];
	        this.days = this.convertValues(source["days"], HeatmapDay);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	
	export class ProjectItem {
	    id: string;
	    projectId: string;
	    projectTitle: string;
	    repoFullName: string;
	    contentType: string;
	    contentNumber: number;
	    title: string;
	    statusName: string;
	    priority: string;
	    iteration: string;
	    url: string;
	    updatedAt: string;
	
	    static createFrom(source: any = {}) {
	        return new ProjectItem(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.projectId = source["projectId"];
	        this.projectTitle = source["projectTitle"];
	        this.repoFullName = source["repoFullName"];
	        this.contentType = source["contentType"];
	        this.contentNumber = source["contentNumber"];
	        this.title = source["title"];
	        this.statusName = source["statusName"];
	        this.priority = source["priority"];
	        this.iteration = source["iteration"];
	        this.url = source["url"];
	        this.updatedAt = source["updatedAt"];
	    }
	}
	
	
	export class SyncSummary {
	    repos: number;
	    commits: number;
	    prs: number;
	    issues: number;
	    reviews: number;
	    projects: number;
	    projectItems: number;
	    contributors: number;
	    durationMs: number;
	    projectScopeMissing: boolean;
	    warnings: string[];
	    syncedAt: string;
	
	    static createFrom(source: any = {}) {
	        return new SyncSummary(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.repos = source["repos"];
	        this.commits = source["commits"];
	        this.prs = source["prs"];
	        this.issues = source["issues"];
	        this.reviews = source["reviews"];
	        this.projects = source["projects"];
	        this.projectItems = source["projectItems"];
	        this.contributors = source["contributors"];
	        this.durationMs = source["durationMs"];
	        this.projectScopeMissing = source["projectScopeMissing"];
	        this.warnings = source["warnings"];
	        this.syncedAt = source["syncedAt"];
	    }
	}
	export class SyncStatus {
	    syncing: boolean;
	    lastSyncedAt: string;
	    projectScopeMissing: boolean;
	    refetchIntervalMinutes: number;
	    lastSummary?: SyncSummary;
	
	    static createFrom(source: any = {}) {
	        return new SyncStatus(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.syncing = source["syncing"];
	        this.lastSyncedAt = source["lastSyncedAt"];
	        this.projectScopeMissing = source["projectScopeMissing"];
	        this.refetchIntervalMinutes = source["refetchIntervalMinutes"];
	        this.lastSummary = this.convertValues(source["lastSummary"], SyncSummary);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	
	export class TrackedItem {
	    id: string;
	    repoFullName: string;
	    itemType: string;
	    number: number;
	    title: string;
	    state: string;
	    isDraft: boolean;
	    author: string;
	    reviewDecision: string;
	    ciStatus: string;
	    labels: string[];
	    additions: number;
	    deletions: number;
	    sectionTitles: string[];
	    url: string;
	    createdAt: string;
	    updatedAt: string;
	    projectStatus?: string[];
	
	    static createFrom(source: any = {}) {
	        return new TrackedItem(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.repoFullName = source["repoFullName"];
	        this.itemType = source["itemType"];
	        this.number = source["number"];
	        this.title = source["title"];
	        this.state = source["state"];
	        this.isDraft = source["isDraft"];
	        this.author = source["author"];
	        this.reviewDecision = source["reviewDecision"];
	        this.ciStatus = source["ciStatus"];
	        this.labels = source["labels"];
	        this.additions = source["additions"];
	        this.deletions = source["deletions"];
	        this.sectionTitles = source["sectionTitles"];
	        this.url = source["url"];
	        this.createdAt = source["createdAt"];
	        this.updatedAt = source["updatedAt"];
	        this.projectStatus = source["projectStatus"];
	    }
	}

}

