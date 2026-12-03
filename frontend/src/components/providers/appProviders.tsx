import CssBaseline from '@mui/material/CssBaseline';
import useMediaQuery from '@mui/material/useMediaQuery';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { SnackbarProvider } from 'notistack';
import { createContext, StrictMode, useContext, useState } from 'react';
import { createBrowserRouter, RouterProvider } from 'react-router-dom';
import I18nProvider from '../i18n/provider';
import { GlobalMusicProvider } from '@/features/music/providers/GlobalMusicProvider';
import GlobalSearchProvider from '../search/GlobalSearchProvider';
import GlobalShortcutsProvider from '../shortcuts/GlobalShortcutsProvider';
import DocumentLanguageSync from '../layout/documentMetadata/DocumentLanguageSync';
import ListRefreshFailureNotice from './listRefreshFailureNotice/ListRefreshFailureNotice';
import NotificationProvider from './notificationProvider';
import ColorSchemeProvider from './colorSchemeProvider';
import SettingsProvider from './settingsProvider';
import { shouldRetryQuery } from './queryRetryPolicy';
import { listingStaleTimeMs } from './queryFreshness';
import { viewportMediaQueries } from '@/theme/visualTokens';

const queryClient = new QueryClient({
    defaultOptions: {
        queries: {
            refetchOnWindowFocus: true,
            refetchOnReconnect: true,
            retry: shouldRetryQuery,
            staleTime: listingStaleTimeMs,
        },
    },
});

const AppChildrenContext = createContext<React.ReactNode>(null);

const RoutedProviders = () => {
    const children = useContext(AppChildrenContext);

    return (
        <NotificationProvider>
            <GlobalMusicProvider>
                <GlobalSearchProvider>
                    <GlobalShortcutsProvider>{children}</GlobalShortcutsProvider>
                </GlobalSearchProvider>
            </GlobalMusicProvider>
        </NotificationProvider>
    );
};

const createAppRouter = () => createBrowserRouter([{ path: '*', element: <RoutedProviders /> }]);

const AppProviders = ({ children }: { children: React.ReactNode }) => {
    const isCompactViewport = useMediaQuery(viewportMediaQueries.belowTablet);
    const [appRouter] = useState(createAppRouter);
    const toastHorizontalAnchor = isCompactViewport ? 'center' : 'right';

    return (
        <QueryClientProvider client={queryClient}>
            <StrictMode>
                <I18nProvider>
                    <SettingsProvider>
                        <SnackbarProvider
                            maxSnack={3}
                            anchorOrigin={{ vertical: 'bottom', horizontal: toastHorizontalAnchor }}
                        >
                            <ColorSchemeProvider>
                                <CssBaseline />
                                <DocumentLanguageSync />
                                <ListRefreshFailureNotice />
                                <AppChildrenContext.Provider value={children}>
                                    <RouterProvider router={appRouter} />
                                </AppChildrenContext.Provider>
                            </ColorSchemeProvider>
                        </SnackbarProvider>
                    </SettingsProvider>
                </I18nProvider>
            </StrictMode>
        </QueryClientProvider>
    );
};

export default AppProviders;
