import type { EmailMessageFilter } from '@/types/email';

export const emailVerdictFilterValues = ['legitimate', 'suspicious', 'malicious'] as const;
export const emailImportanceFilterValues = ['low', 'normal', 'high'] as const;

const accountIdParam = 'account_id';
const verdictParam = 'verdict';
const importanceParam = 'importance';
const pendingOnlyParam = 'pending_only';
export const focusedMessageParam = 'message';

const parsePositiveInteger = (rawValue: string | null): number | undefined => {
	if (rawValue === null || !/^[1-9][0-9]*$/.test(rawValue)) return undefined;
	const parsedValue = Number(rawValue);
	return Number.isSafeInteger(parsedValue) ? parsedValue : undefined;
};

const parseAllowedValue = <AllowedValue extends string>(
	rawValue: string | null,
	allowedValues: readonly AllowedValue[]
): AllowedValue | undefined => allowedValues.find((allowedValue) => allowedValue === rawValue);

export const parseEmailMessageFilter = (searchParams: URLSearchParams): EmailMessageFilter => ({
	accountId: parsePositiveInteger(searchParams.get(accountIdParam)),
	verdict: parseAllowedValue(searchParams.get(verdictParam), emailVerdictFilterValues),
	importance: parseAllowedValue(searchParams.get(importanceParam), emailImportanceFilterValues),
	pendingOnly: searchParams.get(pendingOnlyParam) === 'true' ? true : undefined,
});

export const writeEmailMessageFilter = (
	currentParams: URLSearchParams,
	filter: EmailMessageFilter
): URLSearchParams => {
	const nextParams = new URLSearchParams(currentParams);
	const filterParamEntries: [string, string | undefined][] = [
		[accountIdParam, filter.accountId === undefined ? undefined : String(filter.accountId)],
		[verdictParam, filter.verdict],
		[importanceParam, filter.importance],
		[pendingOnlyParam, filter.pendingOnly ? 'true' : undefined],
	];
	filterParamEntries.forEach(([paramName, paramValue]) => {
		if (paramValue === undefined) {
			nextParams.delete(paramName);
			return;
		}
		nextParams.set(paramName, paramValue);
	});
	return nextParams;
};

export const hasActiveEmailMessageFilter = (filter: EmailMessageFilter): boolean =>
	filter.accountId !== undefined ||
	filter.verdict !== undefined ||
	filter.importance !== undefined ||
	filter.pendingOnly === true;

export const parseFocusedMessageId = (searchParams: URLSearchParams): number | undefined =>
	parsePositiveInteger(searchParams.get(focusedMessageParam));
