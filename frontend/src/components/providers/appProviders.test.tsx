import { render, screen, waitFor } from '@testing-library/react';
import { Route, Routes, useBlocker } from 'react-router-dom';
import AppProviders from './appProviders';

describe('components/providers/appProviders', () => {
    // First test, per the resilience-first rule: render the ENTIRE provider tree
    // with NO service/backend mock. Every query (translations, settings,
    // notifications, ...) fails against a non-existent server, and the tree must
    // still mount and show its children. A provider that assumed a complete
    // backend response would crash here instead.
    it('renders children without any backend mock', async () => {
        render(
            <AppProviders>
                <div>conteudo-app</div>
            </AppProviders>
        );

        await waitFor(() => expect(screen.getByText('conteudo-app')).toBeInTheDocument());
    });

    it('supports useBlocker under the data router', async () => {
        const BlockerProbe = () => {
            useBlocker(false);
            return <div>blocker-ok</div>;
        };

        render(
            <AppProviders>
                <BlockerProbe />
            </AppProviders>
        );

        await waitFor(() => expect(screen.getByText('blocker-ok')).toBeInTheDocument());
    });

    it('resolves descendant routes against the current url', async () => {
        window.history.pushState({}, '', '/music/tracks');

        render(
            <AppProviders>
                <Routes>
                    <Route path="/music/*" element={<div>music-route</div>} />
                    <Route path="/videos/*" element={<div>videos-route</div>} />
                </Routes>
            </AppProviders>
        );

        await waitFor(() => expect(screen.getByText('music-route')).toBeInTheDocument());
        expect(screen.queryByText('videos-route')).not.toBeInTheDocument();
        window.history.pushState({}, '', '/');
    });
});
