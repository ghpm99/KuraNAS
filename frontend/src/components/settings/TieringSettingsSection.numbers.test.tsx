import { fireEvent, render as renderBare, screen, waitFor } from '@testing-library/react';
import { MemoryRouter } from 'react-router-dom';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { SnackbarProvider } from 'notistack';
import { apiBase } from '@/service';
import TieringSettingsSection from './TieringSettingsSection';

jest.mock('./TestPathAction', () => ({
    __esModule: true,
    default: () => null,
}));

jest.mock('@/components/i18n/provider/i18nContext', () => ({
    __esModule: true,
    default: () => ({
        t: (key: string, variables?: Record<string, string>) =>
            variables ? `${key} ${JSON.stringify(variables)}` : key,
    }),
}));

const serverSettings = {
    enabled: true,
    cold_dir_path: '/mnt/cold',
    min_age_days: 90,
    min_size_bytes: 1048576,
    interval_hours: 24,
};
const statusPayload = {
    enabled: true,
    has_run: false,
    status: '',
    job_id: 0,
    started_at: null,
    ended_at: null,
    last_error: '',
};

const numericFields = [
    {
        label: 'SETTINGS_TIERING_MIN_AGE_DAYS',
        serverField: 'min_age_days',
        min: 1,
        max: 3650,
        storedValue: 90,
    },
    {
        label: 'SETTINGS_TIERING_MIN_SIZE_MIB',
        serverField: 'min_size_bytes',
        min: 1,
        max: 1048576,
        storedValue: 1,
    },
    {
        label: 'SETTINGS_TIERING_INTERVAL_HOURS',
        serverField: 'interval_hours',
        min: 1,
        max: 720,
        storedValue: 24,
    },
];

const stubGet = () =>
    jest.spyOn(apiBase, 'get').mockImplementation(async (requestUrl: string) => {
        const responses: Record<string, unknown> = {
            '/tiering/settings': serverSettings,
            '/tiering/status': statusPayload,
            '/tiering/usage': { hot_files: 1, hot_bytes: 1, cold_files: 1, cold_bytes: 1 },
        };
        if (!(requestUrl in responses)) throw new Error(`unexpected GET ${requestUrl}`);
        return { data: responses[requestUrl] };
    });

const render = () =>
    renderBare(
        <QueryClientProvider client={new QueryClient()}>
            <SnackbarProvider>
                <MemoryRouter>
                    <TieringSettingsSection />
                </MemoryRouter>
            </SnackbarProvider>
        </QueryClientProvider>
    );

const findField = async (label: string) =>
    (await screen.findByLabelText(label)) as HTMLInputElement;
const rangeMessage = (min: number, max: number) =>
    `SETTINGS_NUMBER_OUT_OF_RANGE ${JSON.stringify({ min: String(min), max: String(max) })}`;

describe('components/settings/TieringSettingsSection numeric fields', () => {
    afterEach(() => {
        jest.restoreAllMocks();
    });

    describe.each(numericFields)('$label', ({ label, min, max, storedValue }) => {
        it.each(['', '0', '-5', '2.5', String(max + 1)])(
            'shows the range and does not send "%s"',
            async (invalidText) => {
                stubGet();
                const putSpy = jest.spyOn(apiBase, 'put');
                render();
                const field = await findField(label);

                fireEvent.change(field, { target: { value: invalidText } });

                expect(await screen.findByText(rangeMessage(min, max))).toBeInTheDocument();
                expect(field).toHaveAttribute('aria-invalid', 'true');
                expect(field).toHaveAttribute('min', String(min));
                expect(field).toHaveAttribute('max', String(max));
                fireEvent.blur(field);
                expect(putSpy).not.toHaveBeenCalled();
            }
        );

        it('clears the message and saves a valid number', async () => {
            stubGet();
            const putSpy = jest.spyOn(apiBase, 'put').mockResolvedValue({ data: serverSettings });
            render();
            const field = await findField(label);
            fireEvent.change(field, { target: { value: '0' } });
            expect(await screen.findByText(rangeMessage(min, max))).toBeInTheDocument();

            fireEvent.change(field, { target: { value: String(max) } });

            await waitFor(() =>
                expect(screen.queryByText(rangeMessage(min, max))).not.toBeInTheDocument()
            );
            fireEvent.blur(field);
            await waitFor(() => expect(putSpy).toHaveBeenCalledTimes(1));
        });

        it('shows the server message on the rejected field, reverts it and clears the message on edit', async () => {
            stubGet();
            jest.spyOn(apiBase, 'put').mockRejectedValue({
                response: {
                    data: {
                        error: 'mensagem do servidor',
                        field: numericFields.find((entry) => entry.label === label)?.serverField,
                    },
                },
            });
            render();
            const field = await findField(label);
            fireEvent.change(field, { target: { value: storedValue === 2 ? '3' : '2' } });
            fireEvent.blur(field);

            expect(await screen.findByText('mensagem do servidor')).toBeInTheDocument();
            expect(field).toHaveAttribute('aria-invalid', 'true');
            expect(screen.queryByText('SETTINGS_TIERING_SAVE_ERROR')).not.toBeInTheDocument();
            await waitFor(() => expect(field.value).toBe(String(storedValue)));

            fireEvent.change(field, { target: { value: '10' } });

            await waitFor(() =>
                expect(screen.queryByText('mensagem do servidor')).not.toBeInTheDocument()
            );
        });
    });

    it('shows a 400 without field at section level', async () => {
        stubGet();
        jest.spyOn(apiBase, 'put').mockRejectedValue({
            response: { data: { error: 'erro sem campo' } },
        });
        render();
        const field = await findField('SETTINGS_TIERING_MIN_AGE_DAYS');
        fireEvent.change(field, { target: { value: '2' } });
        fireEvent.blur(field);

        expect(await screen.findByText('erro sem campo')).toBeInTheDocument();
        expect(field).toHaveAttribute('aria-invalid', 'false');
    });

    it('shows a 400 with an unknown field at section level', async () => {
        stubGet();
        jest.spyOn(apiBase, 'put').mockRejectedValue({
            response: { data: { error: 'campo estranho', field: 'cold_dir_path' } },
        });
        render();
        const field = await findField('SETTINGS_TIERING_MIN_AGE_DAYS');
        fireEvent.change(field, { target: { value: '2' } });
        fireEvent.blur(field);

        expect(await screen.findByText('campo estranho')).toBeInTheDocument();
        expect(field).toHaveAttribute('aria-invalid', 'false');
    });
});
