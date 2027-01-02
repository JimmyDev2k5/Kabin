export namespace acp {
	
	export class PromptChoice {
	    value: string;
	    name: string;
	
	    static createFrom(source: any = {}) {
	        return new PromptChoice(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.value = source["value"];
	        this.name = source["name"];
	    }
	}
	export class PromptSelector {
	    current: string;
	    choices: PromptChoice[];
	
	    static createFrom(source: any = {}) {
	        return new PromptSelector(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.current = source["current"];
	        this.choices = this.convertValues(source["choices"], PromptChoice);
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
	export class PromptOptions {
	    model?: PromptSelector;
	    effort?: PromptSelector;
	    images: boolean;
	
	    static createFrom(source: any = {}) {
	        return new PromptOptions(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.model = this.convertValues(source["model"], PromptSelector);
	        this.effort = this.convertValues(source["effort"], PromptSelector);
	        this.images = source["images"];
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
	export class PromptSelection {
	    model?: string;
	    effort?: string;
	
	    static createFrom(source: any = {}) {
	        return new PromptSelection(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.model = source["model"];
	        this.effort = source["effort"];
	    }
	}

}

export namespace browseruse {
	
	export class DesktopState {
	    id: string;
	    conversationId: string;
	    runId: string;
	    host: string;
	    phase: string;
	    message?: string;
	    confirmAction?: string;
	    confirmTarget?: string;
	    confirmUrl?: string;
	    running: boolean;
	    fromExtension?: boolean;
	
	    static createFrom(source: any = {}) {
	        return new DesktopState(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.conversationId = source["conversationId"];
	        this.runId = source["runId"];
	        this.host = source["host"];
	        this.phase = source["phase"];
	        this.message = source["message"];
	        this.confirmAction = source["confirmAction"];
	        this.confirmTarget = source["confirmTarget"];
	        this.confirmUrl = source["confirmUrl"];
	        this.running = source["running"];
	        this.fromExtension = source["fromExtension"];
	    }
	}

}

export namespace computeruse {

	export class AppOption {
	    key: string;
	    name: string;
	    path: string;
	    allowed: boolean;
	    missing?: boolean;
	    browser?: boolean;

	    static createFrom(source: any = {}) {
	        return new AppOption(source);
	    }

	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.key = source["key"];
	        this.name = source["name"];
	        this.path = source["path"];
	        this.allowed = source["allowed"];
	        this.missing = source["missing"];
	        this.browser = source["browser"];
	    }
	}
	export class Request {
	    id: string;
	    generation: string;
	    conversationId: string;
	    prompt: string;
	    explicit: boolean;
	    agent: string;
	    model: string;
	    effort: string;
	    locale: string;

	    static createFrom(source: any = {}) {
	        return new Request(source);
	    }

	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.generation = source["generation"];
	        this.conversationId = source["conversationId"];
	        this.prompt = source["prompt"];
	        this.explicit = source["explicit"];
	        this.agent = source["agent"];
	        this.model = source["model"];
	        this.effort = source["effort"];
	        this.locale = source["locale"];
	    }
	}
	export class Snapshot {
	    runId: string;
	    conversationId: string;
	    phase: string;
	    message: string;
	    revision: number;
	    running: boolean;
	    mini?: boolean;
	    approval?: string;
	    preview?: string;
	    step: number;

	    static createFrom(source: any = {}) {
	        return new Snapshot(source);
	    }

	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.runId = source["runId"];
	        this.conversationId = source["conversationId"];
	        this.phase = source["phase"];
	        this.message = source["message"];
	        this.revision = source["revision"];
	        this.running = source["running"];
	        this.mini = source["mini"];
	        this.approval = source["approval"];
	        this.preview = source["preview"];
	        this.step = source["step"];
	    }
	}

}

export namespace contentdemo {
	
	export class Draft {
	    title: string;
	    body: string;
	
	    static createFrom(source: any = {}) {
	        return new Draft(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.title = source["title"];
	        this.body = source["body"];
	    }
	}
	export class Review {
	    verdict: string;
	    findings: string[];
	
	    static createFrom(source: any = {}) {
	        return new Review(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.verdict = source["verdict"];
	        this.findings = source["findings"];
	    }
	}
	export class Round {
	    number: number;
	    write?: string;
	    draft?: Draft;
	    audit?: string;
	    review?: Review;
	
	    static createFrom(source: any = {}) {
	        return new Round(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.number = source["number"];
	        this.write = source["write"];
	        this.draft = this.convertValues(source["draft"], Draft);
	        this.audit = source["audit"];
	        this.review = this.convertValues(source["review"], Review);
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
	export class Run {
	    id: string;
	    topic: string;
	    status: string;
	    prepare: string;
	    criteria?: string[];
	    rounds: Round[];
	    error?: string;
	
	    static createFrom(source: any = {}) {
	        return new Run(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.topic = source["topic"];
	        this.status = source["status"];
	        this.prepare = source["prepare"];
	        this.criteria = source["criteria"];
	        this.rounds = this.convertValues(source["rounds"], Round);
	        this.error = source["error"];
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

}

export namespace drivers {
	
	export class CLIStatus {
	    id: string;
	    name: string;
	    binary: string;
	    resolvedPath?: string;
	    version?: string;
	    updateMethod?: string;
	    acpArgs: string[];
	    status: string;
	    detail?: string;
	    adapterPkg?: string;
	    pinnedVersion?: string;
	    phase: number;
	
	    static createFrom(source: any = {}) {
	        return new CLIStatus(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.binary = source["binary"];
	        this.resolvedPath = source["resolvedPath"];
	        this.version = source["version"];
	        this.updateMethod = source["updateMethod"];
	        this.acpArgs = source["acpArgs"];
	        this.status = source["status"];
	        this.detail = source["detail"];
	        this.adapterPkg = source["adapterPkg"];
	        this.pinnedVersion = source["pinnedVersion"];
	        this.phase = source["phase"];
	    }
	}

}

export namespace main {

	export class ComputerReadiness {
	    mini: boolean;
	    preferences: store.ComputerPreferences;
	    accessibility: boolean;
	    helperError?: string;
	    apps: computeruse.AppOption[];
	    enabled: boolean;
	    generation: string;
	    platform: string;
	    available: boolean;
	    browser: boolean;
	    planner: boolean;
	    blocked: boolean;

	    static createFrom(source: any = {}) {
	        return new ComputerReadiness(source);
	    }

	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.mini = source["mini"];
	        this.preferences = this.convertValues(source["preferences"], store.ComputerPreferences);
	        this.accessibility = source["accessibility"];
	        this.helperError = source["helperError"];
	        this.apps = this.convertValues(source["apps"], computeruse.AppOption);
	        this.enabled = source["enabled"];
	        this.generation = source["generation"];
	        this.platform = source["platform"];
	        this.available = source["available"];
	        this.browser = source["browser"];
	        this.planner = source["planner"];
	        this.blocked = source["blocked"];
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

}

export namespace orchestrator {
	
	export class WorkerSpec {
	    agentId: string;
	    cliId: string;
	    prompt: string;
	
	    static createFrom(source: any = {}) {
	        return new WorkerSpec(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.agentId = source["agentId"];
	        this.cliId = source["cliId"];
	        this.prompt = source["prompt"];
	    }
	}
	export class RunSpec {
	    repoDir: string;
	    workers: WorkerSpec[];
	    capabilityPreset: string;
	
	    static createFrom(source: any = {}) {
	        return new RunSpec(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.repoDir = source["repoDir"];
	        this.workers = this.convertValues(source["workers"], WorkerSpec);
	        this.capabilityPreset = source["capabilityPreset"];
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
	export class SendPromptReq {
	    screenAI?: boolean;
	    screenLimit?: number;
	    conversationId?: string;
	    agentProfileId?: string;
	    retryRunId?: string;
	    projectId: string;
	    repoDir: string;
	    mode: string;
	    cliIds: string[];
	    capabilityPreset: string;
	    prompt: string;
	    locale?: string;
	    selections?: Record<string, acp.PromptSelection>;
	    attachments?: store.AttachmentPreview[];
	
	    static createFrom(source: any = {}) {
	        return new SendPromptReq(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.screenAI = source["screenAI"];
	        this.screenLimit = source["screenLimit"];
	        this.conversationId = source["conversationId"];
	        this.agentProfileId = source["agentProfileId"];
	        this.retryRunId = source["retryRunId"];
	        this.projectId = source["projectId"];
	        this.repoDir = source["repoDir"];
	        this.mode = source["mode"];
	        this.cliIds = source["cliIds"];
	        this.capabilityPreset = source["capabilityPreset"];
	        this.prompt = source["prompt"];
	        this.locale = source["locale"];
	        this.selections = this.convertValues(source["selections"], acp.PromptSelection, true);
	        this.attachments = this.convertValues(source["attachments"], store.AttachmentPreview);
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
	export class SendPromptResult {
	    conversationId: string;
	    runId: string;
	
	    static createFrom(source: any = {}) {
	        return new SendPromptResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.conversationId = source["conversationId"];
	        this.runId = source["runId"];
	    }
	}

}

export namespace store {
	
	export class AgentProfile {
	    id: string;
	    name: string;
	    role: string;
	    cliId: string;
	    instructions: string;
	    color: string;
	
	    static createFrom(source: any = {}) {
	        return new AgentProfile(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.role = source["role"];
	        this.cliId = source["cliId"];
	        this.instructions = source["instructions"];
	        this.color = source["color"];
	    }
	}
	export class AttachmentPreview {
	    name: string;
	    text?: string;
	    mimeType?: string;
	    data?: string;
	
	    static createFrom(source: any = {}) {
	        return new AttachmentPreview(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.text = source["text"];
	        this.mimeType = source["mimeType"];
	        this.data = source["data"];
	    }
	}
	export class AuditEvent {
	    id: number;
	    runId: string;
	    agentId: string;
	    kind: string;
	    payloadJson: string;
	    createdAt: number;
	
	    static createFrom(source: any = {}) {
	        return new AuditEvent(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.runId = source["runId"];
	        this.agentId = source["agentId"];
	        this.kind = source["kind"];
	        this.payloadJson = source["payloadJson"];
	        this.createdAt = source["createdAt"];
	    }
	}
	export class AuditPage {
	    events: AuditEvent[];
	    nextCursor: number;
	    hasMore: boolean;
	
	    static createFrom(source: any = {}) {
	        return new AuditPage(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.events = this.convertValues(source["events"], AuditEvent);
	        this.nextCursor = source["nextCursor"];
	        this.hasMore = source["hasMore"];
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
	export class BrowserChatUpdate {
	    id: number;
	    conversationId: string;
	    runId: string;
	
	    static createFrom(source: any = {}) {
	        return new BrowserChatUpdate(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.conversationId = source["conversationId"];
	        this.runId = source["runId"];
	    }
	}
	export class GeneratedFileCard {
	    id: number;
	    name: string;
	    size: number;
	    mimeType: string;
	
	    static createFrom(source: any = {}) {
	        return new GeneratedFileCard(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.size = source["size"];
	        this.mimeType = source["mimeType"];
	    }
	}
	export class ClarificationOption {
	    label: string;
	    description?: string;
	
	    static createFrom(source: any = {}) {
	        return new ClarificationOption(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.label = source["label"];
	        this.description = source["description"];
	    }
	}
	export class ClarificationQuestion {
	    question: string;
	    options: ClarificationOption[];
	
	    static createFrom(source: any = {}) {
	        return new ClarificationQuestion(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.question = source["question"];
	        this.options = this.convertValues(source["options"], ClarificationOption);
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
	export class ChatPlanStep {
	    text: string;
	    status: string;
	
	    static createFrom(source: any = {}) {
	        return new ChatPlanStep(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.text = source["text"];
	        this.status = source["status"];
	    }
	}
	export class ChatTool {
	    id: string;
	    note?: string;
	    title?: string;
	    kind?: string;
	    status: string;
	    reason?: string;
	
	    static createFrom(source: any = {}) {
	        return new ChatTool(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.note = source["note"];
	        this.title = source["title"];
	        this.kind = source["kind"];
	        this.status = source["status"];
	        this.reason = source["reason"];
	    }
	}
	export class ChatReply {
	    agentId: string;
	    cliId: string;
	    status: string;
	    text: string;
	    errorStage?: string;
	    errorReason?: string;
	    lastMessageId?: number;
	    thought?: boolean;
	    tools?: ChatTool[];
	    plan?: ChatPlanStep[];
	    clarification?: ClarificationQuestion;
	    files?: GeneratedFileCard[];
	
	    static createFrom(source: any = {}) {
	        return new ChatReply(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.agentId = source["agentId"];
	        this.cliId = source["cliId"];
	        this.status = source["status"];
	        this.text = source["text"];
	        this.errorStage = source["errorStage"];
	        this.errorReason = source["errorReason"];
	        this.lastMessageId = source["lastMessageId"];
	        this.thought = source["thought"];
	        this.tools = this.convertValues(source["tools"], ChatTool);
	        this.plan = this.convertValues(source["plan"], ChatPlanStep);
	        this.clarification = this.convertValues(source["clarification"], ClarificationQuestion);
	        this.files = this.convertValues(source["files"], GeneratedFileCard);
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
	export class ChatTurn {
	    runId: string;
	    status: string;
	    prompt: string;
	    attachments?: string[];
	    hasAttachmentPreviews?: boolean;
	    replies: ChatReply[];
	    legacyUncertain?: boolean;
	    startedAt: number;
	    endedAt?: number;
	
	    static createFrom(source: any = {}) {
	        return new ChatTurn(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.runId = source["runId"];
	        this.status = source["status"];
	        this.prompt = source["prompt"];
	        this.attachments = source["attachments"];
	        this.hasAttachmentPreviews = source["hasAttachmentPreviews"];
	        this.replies = this.convertValues(source["replies"], ChatReply);
	        this.legacyUncertain = source["legacyUncertain"];
	        this.startedAt = source["startedAt"];
	        this.endedAt = source["endedAt"];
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
	export class ChatPage {
	    turns: ChatTurn[];
	    nextBefore: number;
	
	    static createFrom(source: any = {}) {
	        return new ChatPage(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.turns = this.convertValues(source["turns"], ChatTurn);
	        this.nextBefore = source["nextBefore"];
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
	
	
	
	
	
	
	export class ComputerPreferences {
	    applications?: Record<string, string>;
	    allowed: Record<string, boolean>;
	    disableAI: boolean;
	    autoCodex: boolean;

	    static createFrom(source: any = {}) {
	        return new ComputerPreferences(source);
	    }

	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.applications = source["applications"];
	        this.allowed = source["allowed"];
	        this.disableAI = source["disableAI"];
	        this.autoCodex = source["autoCodex"];
	    }
	}
	export class ConversationRecord {
	    id: string;
	    projectId: string;
	    title: string;
	    mode: string;
	    cliIdsJson: string;
	    capabilityPreset: string;
	    status: string;
	    createdAt: number;
	    updatedAt: number;
	    canContinue: boolean;
	    agentProfile?: AgentProfile;
	
	    static createFrom(source: any = {}) {
	        return new ConversationRecord(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.projectId = source["projectId"];
	        this.title = source["title"];
	        this.mode = source["mode"];
	        this.cliIdsJson = source["cliIdsJson"];
	        this.capabilityPreset = source["capabilityPreset"];
	        this.status = source["status"];
	        this.createdAt = source["createdAt"];
	        this.updatedAt = source["updatedAt"];
	        this.canContinue = source["canContinue"];
	        this.agentProfile = this.convertValues(source["agentProfile"], AgentProfile);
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
	export class DefaultACPConfig {
	    cliId: string;
	    model?: string;
	    effort?: string;
	
	    static createFrom(source: any = {}) {
	        return new DefaultACPConfig(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.cliId = source["cliId"];
	        this.model = source["model"];
	        this.effort = source["effort"];
	    }
	}
	export class FileDiffEntry {
	    id: number;
	    agentId: string;
	    filePath: string;
	    status: string;
	
	    static createFrom(source: any = {}) {
	        return new FileDiffEntry(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.agentId = source["agentId"];
	        this.filePath = source["filePath"];
	        this.status = source["status"];
	    }
	}
	export class FileDiffPage {
	    files: FileDiffEntry[];
	    nextAfter: number;
	
	    static createFrom(source: any = {}) {
	        return new FileDiffPage(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.files = this.convertValues(source["files"], FileDiffEntry);
	        this.nextAfter = source["nextAfter"];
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
	
	export class GeneratedFilePreview {
	    id: number;
	    name: string;
	    size: number;
	    mimeType: string;
	    text?: string;
	    data?: number[];
	    truncated?: boolean;
	
	    static createFrom(source: any = {}) {
	        return new GeneratedFilePreview(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.size = source["size"];
	        this.mimeType = source["mimeType"];
	        this.text = source["text"];
	        this.data = source["data"];
	        this.truncated = source["truncated"];
	    }
	}
	export class OfficeAgentProfile {
	    profile: AgentProfile;
	    assigned: boolean;
	
	    static createFrom(source: any = {}) {
	        return new OfficeAgentProfile(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.profile = this.convertValues(source["profile"], AgentProfile);
	        this.assigned = source["assigned"];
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
	export class ProjectRecord {
	    id: string;
	    name: string;
	    repoDir: string;
	    pinned: boolean;
	    lastOpenedAt: number;
	
	    static createFrom(source: any = {}) {
	        return new ProjectRecord(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.repoDir = source["repoDir"];
	        this.pinned = source["pinned"];
	        this.lastOpenedAt = source["lastOpenedAt"];
	    }
	}
	export class ScreenImage {
	    id: string;
	    title: string;
	    bytes: number;

	    static createFrom(source: any = {}) {
	        return new ScreenImage(source);
	    }

	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.title = source["title"];
	        this.bytes = source["bytes"];
	    }
	}

}

export namespace stt {
	
	export class Config {
	    wsUrl: string;
	    token: string;
	    model: string;
	    device?: string;
	    ready: boolean;
	    error?: string;
	
	    static createFrom(source: any = {}) {
	        return new Config(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.wsUrl = source["wsUrl"];
	        this.token = source["token"];
	        this.model = source["model"];
	        this.device = source["device"];
	        this.ready = source["ready"];
	        this.error = source["error"];
	    }
	}

}

