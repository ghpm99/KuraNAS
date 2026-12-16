import useI18n from '@/components/i18n/provider/i18nContext';
import { updateAIProvider } from '@/service/aiProviders';
import type { AIProviderDto, UpdateAIProviderRequest } from '@/types/aiProviders';
import { useMutation, useQueryClient } from '@tanstack/react-query';
import { useCallback, useMemo } from 'react';
import { claudeCLIStatusQueryKey } from './claudeCLIStatusQueryKey';
import useSectionAutoSave from './useSectionAutoSave';
import { isWholeNumberInRange } from './wholeNumberRange';

export type ClaudeCLIFormValues = {
	enabled: boolean;
	model: string;
	priority: number;
	binary_path: string;
	config_dir: string;
	batch_size: number;
	timeout_seconds: number;
	allowed_functions: string[];
};

const claudeCLIFormFields: readonly string[] = [
	'enabled',
	'model',
	'priority',
	'binary_path',
	'config_dir',
	'batch_size',
	'timeout_seconds',
	'allowed_functions',
];

const wholeNumberFields: readonly string[] = ['priority', 'batch_size', 'timeout_seconds'];

export const isClaudeCLIFieldValueValid = (field: string, fieldValue: unknown): boolean => {
	if (wholeNumberFields.includes(field)) {
		return isWholeNumberInRange(fieldValue as number, 0, Number.MAX_SAFE_INTEGER);
	}
	return true;
};

const formValuesFromProvider = (provider: AIProviderDto): ClaudeCLIFormValues => ({
	enabled: provider.enabled,
	model: provider.model ?? '',
	priority: provider.priority,
	binary_path: provider.params?.binary_path ?? '',
	config_dir: provider.params?.config_dir ?? '',
	batch_size: provider.params?.batch_size ?? Number.NaN,
	timeout_seconds: provider.params?.timeout_seconds ?? Number.NaN,
	allowed_functions: provider.params?.allowed_functions ?? [],
});

const undefinedWhenBlank = (text: string): string | undefined => (text === '' ? undefined : text);

const undefinedWhenNaN = (candidate: number): number | undefined =>
	Number.isNaN(candidate) ? undefined : candidate;

const requestFromFormValues = (
	provider: AIProviderDto,
	formValues: ClaudeCLIFormValues
): UpdateAIProviderRequest => ({
	enabled: formValues.enabled,
	model: formValues.model,
	base_url: provider.base_url ?? '',
	priority: formValues.priority,
	params: {
		...provider.params,
		binary_path: undefinedWhenBlank(formValues.binary_path),
		config_dir: undefinedWhenBlank(formValues.config_dir),
		batch_size: undefinedWhenNaN(formValues.batch_size),
		timeout_seconds: undefinedWhenNaN(formValues.timeout_seconds),
		allowed_functions: formValues.allowed_functions,
	},
});

const useClaudeCLIProviderAutoSave = (provider: AIProviderDto) => {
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
			void queryClient.invalidateQueries({ queryKey: claudeCLIStatusQueryKey });
		},
	});

	const storedValues = useMemo(() => formValuesFromProvider(provider), [provider]);

	const saveValues = useCallback(
		(formValues: ClaudeCLIFormValues) =>
			saveMutation.mutateAsync(requestFromFormValues(provider, formValues)),
		[provider, saveMutation]
	);

	return useSectionAutoSave<ClaudeCLIFormValues>({
		storedValues,
		saveValues,
		isFieldValueValid: isClaudeCLIFieldValueValid,
		knownFields: claudeCLIFormFields,
		fallbackErrorMessage: t('AI_PROVIDERS_SAVE_ERROR'),
	});
};

export default useClaudeCLIProviderAutoSave;
