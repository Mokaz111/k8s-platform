import { BaseQueryFn } from '@reduxjs/toolkit/query';
import { AxiosError, AxiosRequestConfig } from 'axios';
import request from './request';

export interface AxiosBaseQueryArgs {
  url: string;
  method?: AxiosRequestConfig['method'];
  data?: unknown;
  params?: Record<string, unknown>;
  headers?: Record<string, string>;
  responseType?: AxiosRequestConfig['responseType'];
}

export interface BaseQueryError {
  status?: number;
  data?: unknown;
  message: string;
}

// 统一响应 envelope。成功业务码只有 errcode.OK = 1。
// 文案字段后端写 message，现网响应写 msg，读取时二选一。
interface ApiEnvelope<T = unknown> {
  code: number;
  message?: string;
  msg?: string;
  data: T;
  trace_id?: string;
}

/** 与后端 errcode.OK 相同，成功只有这一个业务码。 */
export const API_SUCCESS_CODE = 1;

export function isApiSuccess(code: number): boolean {
  return code === API_SUCCESS_CODE;
}

export function apiMessage(body: { message?: string; msg?: string } | null | undefined): string {
  return body?.message || body?.msg || '';
}

export const axiosBaseQuery =
  (): BaseQueryFn<AxiosBaseQueryArgs, unknown, BaseQueryError> =>
  async ({ url, method = 'GET', data, params, headers, responseType }, api) => {
    try {
      const result = await request({
        url,
        method,
        data,
        params,
        headers,
        responseType,
        signal: api.signal,
      });
      const body = result.data;
      // 解包统一响应 envelope：成功时返回 data 字段，失败时转为 error
      if (body && typeof body === 'object' && 'code' in (body as Record<string, unknown>)) {
        const env = body as ApiEnvelope;
        if (isApiSuccess(env.code)) {
          return { data: env.data };
        }
        return {
          error: {
            status: result.status,
            data: env,
            message: apiMessage(env) || 'Request failed',
          },
        };
      }
      // 非 envelope（如原始 blob / 纯文本）直接返回
      return { data: body };
    } catch (axiosError) {
      const err = axiosError as AxiosError<{ message?: string; error?: string; msg?: string }>;
      return {
        error: {
          status: err.response?.status,
          data: err.response?.data,
          message:
            apiMessage(err.response?.data) ||
            err.response?.data?.error ||
            err.message ||
            'Request failed',
        },
      };
    }
  };
