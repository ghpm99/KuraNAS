import { screen } from '@testing-library/react';
import { renderWithoutBackend } from '@/shared/test/renderWithoutBackend';
import ConfigWizardScreen from './ConfigWizardScreen';

describe('ConfigWizardScreen without mocks', () => {
    it('mounts against an absent backend and shows the unreachable state with retry', async () => {
        renderWithoutBackend(<ConfigWizardScreen />);

        expect(await screen.findByText('ENV_WIZARD_SERVER_UNREACHABLE')).toBeInTheDocument();
        expect(screen.getByRole('button', { name: 'ENV_WIZARD_RETRY' })).toBeInTheDocument();
        expect(screen.queryByText('undefined')).not.toBeInTheDocument();
    });
});
