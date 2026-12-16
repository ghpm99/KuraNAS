import { renderWithoutBackend } from '@/shared/test/renderWithoutBackend';
import VaultPage from './index';

describe('VaultPage', () => {
    it('renders without a backend', () => {
        expect(() => renderWithoutBackend(<VaultPage />)).not.toThrow();
    });
});
