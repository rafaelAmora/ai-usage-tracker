export interface EventoConsumo {

  event_id: string;

  tool: string;

  quantity: number;

  cost_usd: number;

  timestamp: string;

}



export interface ResumoFerramenta {

  quantity: number;

  cost_usd: number;

  events: number;

}



export interface Resumo {

  developer_id: string;

  month: string;

  total_cost_usd: number;

  total_events: number;

  by_tool: Record<string, ResumoFerramenta>;

  last_activity: string;

}



export interface Consulta {

  resumo: Resumo | null;

  eventos: EventoConsumo[];

}

export const UNIDADES: Record<string, string> = {

  devin: 'ACUs',

  copilot: 'requisições',

  bedrock: 'tokens',

};
