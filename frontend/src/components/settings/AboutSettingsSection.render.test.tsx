import { screen } from '@testing-library/react';
import {
    AboutContextProvider,
    type AboutContextType,
} from '@/components/providers/aboutProvider/AboutContext';
import { renderWithoutBackend } from '@/shared/test/renderWithoutBackend';
import AboutSettingsSection from './AboutSettingsSection';

const serverAbout = { version: '2.4.0' } as AboutContextType;

describe('AboutSettingsSection without mocks', () => {
    it('mounts without the about provider and shows the unavailable version with a link to the about screen', () => {
        renderWithoutBackend(<AboutSettingsSection />);

        expect(screen.getByRole('heading', { level: 2 })).toBeInTheDocument();
        expect(screen.getByText(/SETTINGS_ABOUT_VERSION_UNKNOWN/)).toBeInTheDocument();
        expect(screen.getByRole('link', { name: 'SETTINGS_ABOUT_OPEN' })).toHaveAttribute(
            'href',
            '/about'
        );
        expect(screen.queryByText('undefined')).not.toBeInTheDocument();
    });

    it('shows the server version when the about provider has loaded', () => {
        renderWithoutBackend(
            <AboutContextProvider value={serverAbout}>
                <AboutSettingsSection />
            </AboutContextProvider>
        );

        expect(screen.getByText(/2\.4\.0/)).toBeInTheDocument();
        expect(screen.queryByText(/SETTINGS_ABOUT_VERSION_UNKNOWN/)).not.toBeInTheDocument();
    });
});
