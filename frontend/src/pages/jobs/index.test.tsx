import { renderWithoutBackend } from '@/shared/test/renderWithoutBackend';
import JobsPage from './index';

describe('JobsPage', () => {
    it('mounts without a backend', () => {
        expect(() => renderWithoutBackend(<JobsPage />)).not.toThrow();
    });
});
