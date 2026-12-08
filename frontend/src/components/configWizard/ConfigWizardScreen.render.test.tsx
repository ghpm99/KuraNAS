import { screen } from '@testing-library/react';
import { apiBase } from '@/service';
import { renderWithoutBackend } from '@/shared/test/renderWithoutBackend';
import ConfigWizardScreen from './ConfigWizardScreen';

describe('ConfigWizardScreen without mocks', () => {
    afterEach(() => {
        jest.restoreAllMocks();
    });

    it('mounts against an absent backend and shows the unreachable state with retry', async () => {
        renderWithoutBackend(<ConfigWizardScreen />);

        expect(await screen.findByText('ENV_WIZARD_SERVER_UNREACHABLE')).toBeInTheDocument();
        expect(screen.getByRole('button', { name: 'ENV_WIZARD_RETRY' })).toBeInTheDocument();
        expect(screen.queryByText('undefined')).not.toBeInTheDocument();
    });

    it('survives an empty configuration payload without crashing', async () => {
        jest.spyOn(apiBase, 'get').mockResolvedValue({ data: {} });

        renderWithoutBackend(<ConfigWizardScreen />);

        expect(await screen.findByRole('button', { name: 'ENV_NEXT' })).toBeInTheDocument();
        expect(screen.queryByText('undefined')).not.toBeInTheDocument();
        expect(screen.queryByText('NaN')).not.toBeInTheDocument();
    });
});
