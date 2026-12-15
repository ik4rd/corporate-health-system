import type {
  ApiErrorResponse,
  Cohorts,
  CohortFilters,
  Distribution,
  EmployeeSyntheticResponse,
  EmployerSyntheticResponse,
  FamilyResponse,
  InsurerSyntheticResponse,
  Me,
  Member,
  Meta,
  ObservationsResponse,
  Overview,
  ProfileUpdate,
  ProgramsResponse,
  RecommendationsResponse,
  Risk,
  RiskFactors,
  RiskHistoryResponse,
  Role,
  SavedScenario,
  ScenarioInput,
  ScenarioListResponse,
  ScenarioResult,
  Simulation,
  SimulationInput,
  Suppressed,
  SurveyInput,
  SurveyResponse,
  SurveyWriteResponse,
  TrendFilters,
  Trends,
  WearableResponse,
} from "./types";

const BASE = "/api/v1";

export class ApiError extends Error {
  status: number;
  code: string;
  fields?: Record<string, string>;

  constructor(
    status: number,
    code: string,
    message: string,
    fields?: Record<string, string>,
  ) {
    super(message);
    this.status = status;
    this.code = code;
    this.fields = fields;
  }
}

type RequestOptions = Omit<RequestInit, "body"> & { body?: unknown };

async function raw<T>(path: string, options: RequestOptions = {}): Promise<T> {
  const headers = new Headers(options.headers);
  if (options.body !== undefined) {
    headers.set("Content-Type", "application/json");
  }
  const response = await fetch(`${BASE}${path}`, {
    ...options,
    cache: "no-store",
    headers,
    credentials: "include",
    body: options.body === undefined ? undefined : JSON.stringify(options.body),
  });
  if (response.status === 204) {
    return undefined as T;
  }
  if (!response.ok) {
    const payload = (await response
      .json()
      .catch(() => null)) as ApiErrorResponse | null;
    throw new ApiError(
      response.status,
      payload?.error?.code ?? "REQUEST_FAILED",
      payload?.error?.message ?? "Не удалось выполнить запрос",
      payload?.error?.fields,
    );
  }
  return response.json() as Promise<T>;
}

type Session = { version: number; refresh?: Promise<void> };
let session: Session | null = { version: 0 };
let authChange: Promise<unknown> | undefined;
const expiryListeners = new Set<() => void>();

export function onSessionExpired(listener: () => void) {
  expiryListeners.add(listener);
  return () => expiryListeners.delete(listener);
}

function expire(current: Session) {
  if (current !== session) return;
  session = { version: 0 };
  expiryListeners.forEach((listener) => listener());
}

async function changeSession<T>(path: string, body?: unknown): Promise<T> {
  const pending = authChange ?? session?.refresh;
  session = null;
  const send = () => raw<T>(path, { method: "POST", body });
  const change = pending ? pending.then(send, send) : send();
  authChange = change;
  try {
    return await change;
  } finally {
    if (authChange === change) {
      authChange = undefined;
      session = { version: 0 };
    }
  }
}

async function request<T>(
  path: string,
  options: RequestOptions = {},
  retry = true,
): Promise<T> {
  const current = session;
  const version = current?.version;
  try {
    return await raw<T>(path, options);
  } catch (error) {
    if (
      !(error instanceof ApiError) ||
      error.status !== 401 ||
      !current ||
      current !== session
    ) {
      throw error;
    }
    if (!retry) {
      if (current.version === version) expire(current);
      throw error;
    }
    if (current.version === version) {
      current.refresh ??= raw<Me>("/auth/refresh", { method: "POST" })
        .then(
          () => {
            current.version++;
          },
          () => expire(current),
        )
        .finally(() => {
          current.refresh = undefined;
        });
      await current.refresh;
    }
    if (current !== session) throw error;
    return request<T>(path, options, false);
  }
}

function query(filters: Record<string, string | number | undefined>): string {
  const params = new URLSearchParams();
  for (const [key, value] of Object.entries(filters)) {
    if (value !== undefined && value !== "") {
      params.set(key, String(value));
    }
  }
  const serialized = params.toString();
  return serialized ? `?${serialized}` : "";
}

export const api = {
  meta: () => raw<Meta>("/meta"),
  me: () => request<Me>("/me"),
  login: (email: string, password: string) =>
    changeSession<Me>("/auth/login", { email, password }),
  demoLogin: (role: Role) => changeSession<Me>("/auth/demo", { role }),
  logout: () => changeSession<void>("/auth/logout"),

  profile: () => request<Member>("/employee/profile"),
  updateProfile: (body: ProfileUpdate) =>
    request<Member>("/employee/profile", { method: "PUT", body }),
  family: () => request<FamilyResponse>("/employee/family"),
  survey: () => request<SurveyResponse>("/employee/survey"),
  saveSurvey: (body: SurveyInput) =>
    request<SurveyWriteResponse>("/employee/survey", { method: "PUT", body }),
  completeSurvey: () =>
    request<SurveyWriteResponse>("/employee/survey/complete", {
      method: "POST",
    }),
  wearables: () => request<WearableResponse>("/employee/wearables"),
  observations: () => request<ObservationsResponse>("/employee/observations"),
  calculateRisk: () =>
    request<Risk>("/employee/risks/findrisc/calculate", { method: "POST" }),
  latestRisk: () => request<Risk>("/employee/risks/latest?model=FINDRISC"),
  riskHistory: () =>
    request<RiskHistoryResponse>("/employee/risks/history?model=FINDRISC"),
  recommendations: () =>
    request<RecommendationsResponse>("/employee/recommendations"),
  generateEmployeeData: () =>
    request<EmployeeSyntheticResponse>("/employee/synthetic-data", {
      method: "POST",
    }),

  overview: () => request<Overview | Suppressed>("/employer/overview"),
  distribution: (filters: CohortFilters = {}) =>
    request<Distribution | Suppressed>(
      `/employer/risk-distribution${query(filters)}`,
    ),
  riskFactors: (filters: CohortFilters = {}) =>
    request<RiskFactors | Suppressed>(
      `/employer/risk-factors${query(filters)}`,
    ),
  cohorts: (filters: CohortFilters = {}) =>
    request<Cohorts | Suppressed>(`/employer/cohorts${query(filters)}`),
  trends: (filters: TrendFilters = {}) =>
    request<Trends>(`/employer/trends${query(filters)}`),
  simulateEmployerScenario: (input: SimulationInput) =>
    request<Simulation | Suppressed>("/employer/scenarios/simulate", {
      method: "POST",
      body: input,
    }),
  dataQuality: () => request<Overview | Suppressed>("/employer/data-quality"),
  employerPrograms: () => request<ProgramsResponse>("/employer/programs"),
  generateEmployerData: (employees: number) =>
    request<EmployerSyntheticResponse>("/employer/synthetic-data", {
      method: "POST",
      body: { employees },
    }),

  insurerOverview: () => request<Overview | Suppressed>("/insurer/overview"),
  insurerPrograms: () => request<ProgramsResponse>("/insurer/programs"),
  calculateScenario: (input: ScenarioInput) =>
    request<ScenarioResult>("/insurer/cost-scenarios/calculate", {
      method: "POST",
      body: input,
    }),
  saveScenario: (input: ScenarioInput) =>
    request<SavedScenario>("/insurer/cost-scenarios", {
      method: "POST",
      body: input,
    }),
  scenarios: () => request<ScenarioListResponse>("/insurer/cost-scenarios"),
  scenario: (id: string) =>
    request<SavedScenario>(`/insurer/cost-scenarios/${id}`),
  generateInsurerData: (scenarios: number) =>
    request<InsurerSyntheticResponse>("/insurer/synthetic-data", {
      method: "POST",
      body: { scenarios },
    }),
};
