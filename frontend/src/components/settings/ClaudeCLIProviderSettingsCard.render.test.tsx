import { screen } from '@testing-library/react';
import { renderWithoutBackend } from '@/shared/test/renderWithoutBackend';
import type { AIProviderDto } from '@/types/aiProviders';
import ClaudeCLIProviderSettingsCard from './ClaudeCLIProviderSettingsCard';

const claudeProviderWithoutParams = {
	name: 'claude_cli',
	enabled: false,
	model: '',
	priority: 4,
} as unknown as AIProviderDto;

describe('ClaudeCLIProviderSettingsCard without mocks', () => {
	it('renders a provider with no params and no backend without crashing', () => {
		renderWithoutBackend(<ClaudeCLIProviderSettingsCard provider={claudeProviderWithoutParams} />);

		expect(screen.getByRole('switch')).not.toBeChecked();
		expect(screen.getByRole('group')).toBeInTheDocument();
		expect(screen.getByRole('button')).toBeEnabled();
		expect(screen.queryByText('NaN')).not.toBeInTheDocument();
		expect(screen.queryByText('undefined')).not.toBeInTheDocument();
	});
});
