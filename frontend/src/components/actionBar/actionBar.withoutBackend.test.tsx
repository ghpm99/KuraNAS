import FileProvider from '@/features/files/providers/fileProvider';
import { expectRendersWithoutBackend } from '@/shared/test/renderWithoutBackend';
import { ActionBar } from './actionBar';

describe('components/actionBar without backend', () => {
    it('renders inside the real file provider without service mocks', () => {
        expectRendersWithoutBackend(
            <FileProvider>
                <ActionBar />
            </FileProvider>
        );
    });
});
