import { screen } from '@testing-library/react';
import { renderWithoutBackend } from '@/shared/test/renderWithoutBackend';
import type { AIProviderDto } from '@/types/aiProviders';
import AIProviderSettingsCard from './AIProviderSettingsCard';

const anthropicProviderWithoutParams: AIProviderDto = {
    name: 'anthropic',
    enabled: false,
    model: 'claude',
    base_url: '',
    priority: 3,
    params: {},
    requires_api_key: true,
    api_key_configured: false,
};

describe('AIProviderSettingsCard without mocks', () => {
    it('renders a provider with no tuning params and no backend without crashing', () => {
        renderWithoutBackend(<AIProviderSettingsCard provider={anthropicProviderWithoutParams} />);

        expect(screen.getByRole('switch')).toBeDisabled();
        expect(screen.getByLabelText(/Timeout|timeout/i)).toHaveValue(null);
        expect(screen.queryByText('NaN')).not.toBeInTheDocument();
        expect(screen.queryByText('undefined')).not.toBeInTheDocument();
    });
});
