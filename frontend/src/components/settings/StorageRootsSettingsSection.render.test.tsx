import { screen } from '@testing-library/react';
import { apiBase } from '@/service';
import { renderWithoutBackend } from '@/shared/test/renderWithoutBackend';
import StorageRootsSettingsSection from './StorageRootsSettingsSection';

describe('StorageRootsSettingsSection without mocks', () => {
    afterEach(() => {
        jest.restoreAllMocks();
    });

    it('mounts against an absent backend and shows the load error instead of crashing', async () => {
        renderWithoutBackend(<StorageRootsSettingsSection />);

        expect(screen.getByRole('heading', { level: 2 })).toBeInTheDocument();
        expect(await screen.findByRole('alert')).toBeInTheDocument();
        expect(screen.queryByRole('switch')).not.toBeInTheDocument();
        expect(screen.queryByText('undefined')).not.toBeInTheDocument();
    });

    it('survives a root missing its fields and facts that fail', async () => {
        jest.spyOn(apiBase, 'get').mockImplementation(async (url: string) => {
            if (url === '/storage-roots') return { data: [{ id: 7 }] };
            throw new Error(`absent ${url}`);
        });

        renderWithoutBackend(<StorageRootsSettingsSection />);

        expect(await screen.findByRole('switch')).toBeInTheDocument();
        expect(screen.queryByText('undefined')).not.toBeInTheDocument();
    });
});
