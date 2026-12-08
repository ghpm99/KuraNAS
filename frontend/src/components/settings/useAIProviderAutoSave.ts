import useI18n from '@/components/i18n/provider/i18nContext';
import { updateAIProvider } from '@/service/aiProviders';
import type { AIProviderDto, UpdateAIProviderRequest } from '@/types/aiProviders';
import { useMutation, useQueryClient } from '@tanstack/react-query';
import { useCallback, useMemo } from 'react';
import useSectionAutoSave from './useSectionAutoSave';
import { isWholeNumberInRange } from './wholeNumberRange';

export type AIProviderFormValues = {
	enabled: boolean;
	model: string;
	base_url: string;
	priority: number;
	timeout_seconds: number;
	keep_alive: string;
};

const aiProviderFormFields: readonly string[] = [
	'enabled',
	'model',
	'base_url',
	'priority',
	'timeout_seconds',
	'keep_alive',
];

const maxWholeNumber = Number.MAX_SAFE_INTEGER;

export const isAIProviderFieldValueValid = (field: string, value: unknown): boolean => {
	if (field === 'priority' || field === 'timeout_seconds') {
		return isWholeNumberInRange(value as number, 0, maxWholeNumber);
	}
	return true;
};

const formValuesFromProvider = (provider: AIProviderDto): AIProviderFormValues => ({
	enabled: provider.enabled,
	model: provider.model,
	base_url: provider.base_url,
	priority: provider.priority,
	timeout_seconds: provider.params.timeout_seconds ?? Number.NaN,
	keep_alive: provider.params.keep_alive ?? '',
});

const requestFromFormValues = (
	provider: AIProviderDto,
	formValues: AIProviderFormValues
): UpdateAIProviderRequest => ({
	enabled: formValues.enabled,
	model: formValues.model,
	base_url: formValues.base_url,
	priority: formValues.priority,
	params: {
		...provider.params,
		timeout_seconds: Number.isNaN(formValues.timeout_seconds)
			? undefined
			: formValues.timeout_seconds,
		keep_alive: formValues.keep_alive === '' ? undefined : formValues.keep_alive,
	},
});

const useAIProviderAutoSave = (provider: AIProviderDto) => {
	const { t } = useI18n();
	const queryClient = useQueryClient();

	const saveMutation = useMutation({
		mutationFn: (request: UpdateAIProviderRequest) => updateAIProvider(provider.name, request),
		onSuccess: (updatedProvider) => {
			queryClient.setQueryData<AIProviderDto[]>(['ai-providers'], (currentProviders = []) =>
				currentProviders.map((currentProvider) =>
					currentProvider.name === updatedProvider.name ? updatedProvider : currentProvider
				)
			);
		},
	});

	const storedValues = useMemo(() => formValuesFromProvider(provider), [provider]);

	const saveValues = useCallback(
		(formValues: AIProviderFormValues) =>
			saveMutation.mutateAsync(requestFromFormValues(provider, formValues)),
		[provider, saveMutation]
	);

	return useSectionAutoSave<AIProviderFormValues>({
		storedValues,
		saveValues,
		isFieldValueValid: isAIProviderFieldValueValid,
		knownFields: aiProviderFormFields,
		fallbackErrorMessage: t('AI_PROVIDERS_SAVE_ERROR'),
	});
};

export default useAIProviderAutoSave;
