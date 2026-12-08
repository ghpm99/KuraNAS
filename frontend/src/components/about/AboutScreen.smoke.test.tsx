import { expectRendersWithoutBackend } from '@/shared/test/renderWithoutBackend';
import { AboutProvider } from '@/components/providers/aboutProvider';
import AboutScreen from './AboutScreen';

describe('AboutScreen (no-mock render)', () => {
    it('renders without throwing when the backend is unavailable', () => {
        expectRendersWithoutBackend(
            <AboutProvider>
                <AboutScreen />
            </AboutProvider>
        );
    });
});
