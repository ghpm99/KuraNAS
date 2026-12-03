import { fireEvent, render, screen, waitFor, within } from '@testing-library/react';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { SnackbarProvider } from 'notistack';
import ActivityDiaryProvider from '@/components/providers/activityDiaryProvider';
import ActivityList from '@/components/activityDiary/ActivityList/ActivityList';
import { apiBase } from '@/service';

jest.mock('@/service', () => ({
    apiBase: { get: jest.fn(), post: jest.fn(), put: jest.fn(), delete: jest.fn() },
}));

jest.mock('@/components/i18n/provider/i18nContext', () => ({
    __esModule: true,
    default: () => ({
        t: (key: string, variables?: Record<string, unknown>) =>
            variables ? `${key}:${JSON.stringify(variables)}` : key,
    }),
}));

const mockedApi = apiBase as unknown as {
    get: jest.Mock;
    post: jest.Mock;
    put: jest.Mock;
    delete: jest.Mock;
};

const finishedActivity = {
    id: 5,
    name: 'Treino',
    description: 'Corrida',
    start_time: '2026-06-01T10:00:20.123Z',
    end_time: { HasValue: true, Value: '2026-06-01T11:00:40.456Z' },
    ended_at: '2026-06-01T11:00:40.456Z',
    duration: 3600,
};

const runningActivity = {
    id: 7,
    name: 'Leitura',
    description: 'Livro',
    start_time: '2026-06-01T12:00:00Z',
    end_time: { HasValue: false, Value: '' },
    ended_at: null,
    duration: 0,
};

const renderList = () => {
    const client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
    return render(
        <QueryClientProvider client={client}>
            <SnackbarProvider>
                <ActivityDiaryProvider>
                    <ActivityList />
                </ActivityDiaryProvider>
            </SnackbarProvider>
        </QueryClientProvider>
    );
};

const openEditorFor = async (activityName: string) => {
    const row = (await screen.findByText(activityName)).closest('tr')!;
    fireEvent.click(within(row).getByRole('button', { name: 'ACTIVITY_EDIT' }));
    return screen.findByRole('dialog');
};

const typeInto = (dialog: HTMLElement, labelKey: string, newValue: string) => {
    fireEvent.change(within(dialog).getByLabelText(labelKey), { target: { value: newValue } });
};

describe('components/activityDiary/ActivityEditDialog (seam)', () => {
    beforeEach(() => {
        jest.clearAllMocks();
        mockedApi.get.mockImplementation((url: string) => {
            if (url === '/diary/summary')
                return Promise.resolve({ data: { total: 2, longest: null } });
            return Promise.resolve({
                data: {
                    items: [runningActivity, finishedActivity],
                    pagination: { has_next: false },
                },
            });
        });
        mockedApi.put.mockResolvedValue({ data: finishedActivity });
    });

    it('opens filled with the finished activity', async () => {
        renderList();

        const dialog = await openEditorFor('Treino');

        expect(within(dialog).getByDisplayValue('Treino')).toBeInTheDocument();
        expect(within(dialog).getByDisplayValue('Corrida')).toBeInTheDocument();
        expect(within(dialog).getByLabelText('ACTIVITY_EDIT_END')).not.toBeDisabled();
        expect(within(dialog).getByRole('checkbox')).not.toBeChecked();
    });

    it('opens with the in-progress box checked and the end field disabled for a running activity', async () => {
        renderList();

        const dialog = await openEditorFor('Leitura');

        expect(within(dialog).getByRole('checkbox')).toBeChecked();
        expect(within(dialog).getByLabelText('ACTIVITY_EDIT_END')).toBeDisabled();
    });

    it('saves the changed name and end with exact ISO instants through PUT /diary/5', async () => {
        renderList();
        const dialog = await openEditorFor('Treino');

        typeInto(dialog, 'ACTIVITY_NAME_LABEL', '  Treino leve  ');
        typeInto(dialog, 'ACTIVITY_EDIT_END', '2026-06-01T12:30');
        fireEvent.click(within(dialog).getByRole('button', { name: 'ACTIVITY_EDIT_SAVE' }));

        await waitFor(() => expect(mockedApi.put).toHaveBeenCalledTimes(1));
        expect(mockedApi.put).toHaveBeenCalledWith('/diary/5', {
            name: 'Treino leve',
            description: 'Corrida',
            start_time: '2026-06-01T10:00:20.123Z',
            ended_at: new Date('2026-06-01T12:30').toISOString(),
        });
        await waitFor(() => expect(screen.queryByRole('dialog')).not.toBeInTheDocument());
    });

    it('keeps the untouched start and end instants exactly when only the name changes', async () => {
        renderList();
        const dialog = await openEditorFor('Treino');

        typeInto(dialog, 'ACTIVITY_NAME_LABEL', 'Treino pesado');
        fireEvent.click(within(dialog).getByRole('button', { name: 'ACTIVITY_EDIT_SAVE' }));

        await waitFor(() =>
            expect(mockedApi.put).toHaveBeenCalledWith('/diary/5', {
                name: 'Treino pesado',
                description: 'Corrida',
                start_time: '2026-06-01T10:00:20.123Z',
                ended_at: '2026-06-01T11:00:40.456Z',
            })
        );
    });

    it('sends ended_at null when marked as in progress', async () => {
        renderList();
        const dialog = await openEditorFor('Treino');

        fireEvent.click(within(dialog).getByRole('checkbox'));
        fireEvent.click(within(dialog).getByRole('button', { name: 'ACTIVITY_EDIT_SAVE' }));

        await waitFor(() =>
            expect(mockedApi.put).toHaveBeenCalledWith(
                '/diary/5',
                expect.objectContaining({ ended_at: null })
            )
        );
    });

    it('keeps the dialog open with the typed data and the exact server message on conflict', async () => {
        const conflictMessage =
            'O horário se sobrepõe à atividade "Reunião" (03/12/2026 09:30 – 03/12/2026 10:15)';
        mockedApi.put.mockRejectedValue({ response: { data: { error: conflictMessage } } });
        renderList();
        const dialog = await openEditorFor('Treino');

        typeInto(dialog, 'ACTIVITY_NAME_LABEL', 'Treino novo');
        fireEvent.click(within(dialog).getByRole('button', { name: 'ACTIVITY_EDIT_SAVE' }));

        expect(await within(dialog).findByText(conflictMessage)).toBeInTheDocument();
        expect(screen.getByRole('dialog')).toBeInTheDocument();
        expect(within(dialog).getByDisplayValue('Treino novo')).toBeInTheDocument();
    });

    it('falls back to ACTIVITY_EDIT_ERROR when the failure carries no server text', async () => {
        mockedApi.put.mockRejectedValue(new Error('network down'));
        renderList();
        const dialog = await openEditorFor('Treino');

        fireEvent.click(within(dialog).getByRole('button', { name: 'ACTIVITY_EDIT_SAVE' }));

        expect(await within(dialog).findByText('ACTIVITY_EDIT_ERROR')).toBeInTheDocument();
    });

    it('shows the name validation error and does not call PUT when the name is empty', async () => {
        renderList();
        const dialog = await openEditorFor('Treino');

        typeInto(dialog, 'ACTIVITY_NAME_LABEL', '   ');
        fireEvent.click(within(dialog).getByRole('button', { name: 'ACTIVITY_EDIT_SAVE' }));

        expect(await within(dialog).findByText('ACTIVITY_NAME_EMPTY_ERROR')).toBeInTheDocument();
        expect(mockedApi.put).not.toHaveBeenCalled();
    });

    it('closes without calling PUT when cancelled', async () => {
        renderList();
        const dialog = await openEditorFor('Treino');

        typeInto(dialog, 'ACTIVITY_NAME_LABEL', 'Descartado');
        fireEvent.click(within(dialog).getByRole('button', { name: 'ACTION_CANCEL' }));

        await waitFor(() => expect(screen.queryByRole('dialog')).not.toBeInTheDocument());
        expect(mockedApi.put).not.toHaveBeenCalled();
    });
});
