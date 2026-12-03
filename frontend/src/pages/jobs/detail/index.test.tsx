import { renderWithoutBackend } from '@/shared/test/renderWithoutBackend';
import JobDetailPage from './index';

describe('JobDetailPage', () => {
    it('mounts without a backend', () => {
        expect(() => renderWithoutBackend(<JobDetailPage />)).not.toThrow();
    });
});
