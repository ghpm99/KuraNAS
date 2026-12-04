import { screen } from '@testing-library/react';
import { apiBase } from '@/service';
import { renderWithoutBackend } from '@/shared/test/renderWithoutBackend';
import TieringSettingsSection from './TieringSettingsSection';

describe('TieringSettingsSection without mocks', () => {
    afterEach(() => {
        jest.restoreAllMocks();
    });

    it('mounts against an absent backend and shows the load error instead of the form', async () => {
        renderWithoutBackend(<TieringSettingsSection />);

        expect(screen.getByRole('heading', { level: 2 })).toBeInTheDocument();
        expect((await screen.findAllByRole('alert')).length).toBeGreaterThan(0);
        expect(screen.queryByRole('switch')).not.toBeInTheDocument();
        expect(screen.queryByText('undefined')).not.toBeInTheDocument();
    });

    it('survives empty objects from every endpoint without showing the form', async () => {
        jest.spyOn(apiBase, 'get').mockResolvedValue({ data: {} });

        renderWithoutBackend(<TieringSettingsSection />);

        expect((await screen.findAllByRole('alert')).length).toBeGreaterThan(0);
        expect(screen.queryByRole('switch')).not.toBeInTheDocument();
        expect(screen.queryByText('undefined')).not.toBeInTheDocument();
        expect(screen.queryByText('NaN')).not.toBeInTheDocument();
    });
});
