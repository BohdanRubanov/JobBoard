export type ApiErrorBody = {
  code: string;
  message: string;
  details?: Record<string, string | number | boolean | null>;
};

export type ApiErrorResponse = {
  error: ApiErrorBody;
};

export type ApiSuccessResponse<TData, TMeta = undefined> = TMeta extends undefined
  ? {
      data: TData;
    }
  : {
      data: TData;
      meta: TMeta;
    };

export type PaginationMeta = {
  limit: number;
  offset: number;
  returned: number;
  total?: number;
  nextOffset?: number;
  nextCursor?: string | null;
};
