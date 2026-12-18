import { useData } from "../../lib/api";

/** fury.yaml, as the server gives it. */
export type Config = {
  repos: string[];
  priorities: { values: string[]; default: string };
  labels:
    | {
        name: string;
        single: boolean;
        values: { name: string; description?: string }[];
      }[]
    | null;
  views: { name: string; query: string }[] | null;
};

export const useConfig = () => useData<Config>("config");
