import { fireEvent, render, screen } from '@testing-library/react';
import ActivityDiaryProvider from '.';
import { useActivityDiary } from './ActivityDiaryContext';
import { toDiaryDayKey } from './diaryDay';

const mockUseQuery = jest.fn();
const mockUseInfiniteQuery = jest.fn();
const mockUseMutation = jest.fn();
const mockEnqueueSnackbar = jest.fn();
const mockGetActivityDiarySummary = jest.fn();
const mockGetActivityDiaryEntries = jest.fn();
const mockCreateActivityDiaryEntry = jest.fn();
const mockDuplicateActivityDiaryEntry = jest.fn();

jest.mock('@tanstack/react-query', () => ({
    useQuery: (...args: any[]) => mockUseQuery(...args),
    useInfiniteQuery: (...args: any[]) => mockUseInfiniteQuery(...args),
    useMutation: (...args: any[]) => mockUseMutation(...args),
    useQueryClient: () => ({ invalidateQueries: jest.fn() }),
}));

jest.mock('@/service/activityDiary', () => ({
    getActivityDiarySummary: (...args: any[]) => mockGetActivityDiarySummary(...args),
    getActivityDiaryEntries: (...args: any[]) => mockGetActivityDiaryEntries(...args),
    createActivityDiaryEntry: (...args: any[]) => mockCreateActivityDiaryEntry(...args),
    duplicateActivityDiaryEntry: (...args: any[]) => mockDuplicateActivityDiaryEntry(...args),
    stopActivityDiaryEntry: jest.fn(),
}));

jest.mock('notistack', () => ({
    useSnackbar: () => ({ enqueueSnackbar: mockEnqueueSnackbar }),
}));

jest.mock('@/components/i18n/provider/i18nContext', () => ({
    __esModule: true,
    default: () => ({
        t: (key: string) =>
            (
                ({
                    ACTIVITY_CREATE_SUCCESS: 'Atividade adicionada com sucesso!',
                    ACTIVITY_CREATE_ERROR: 'Erro ao adicionar atividade.',
                    ACTIVITY_DUPLICATE_SUCCESS: 'Atividade duplicada com sucesso!',
                    ACTIVITY_DUPLICATE_ERROR: 'Erro ao duplicar atividade.',
                    ACTIVITY_NAME_MAX_ERROR: 'O nome pode ter no máximo 200 caracteres',
                    ACTIVITY_NAME_EMPTY_ERROR: 'O nome não pode ficar vazio',
                    ACTIVITY_DESCRIPTION_MAX_ERROR: 'A descrição pode ter no máximo 256 caracteres',
                }) as Record<string, string>
            )[key] ?? key,
    }),
}));

const Harness = () => {
    const context = useActivityDiary();
    return (
        <div>
            <form onSubmit={context.handleSubmit} aria-label="diary-form">
                <input
                    aria-label="name"
                    value={context.form.name}
                    onChange={(e) => context.handleNameChange(e.target.value)}
                />
                <textarea
                    aria-label="description"
                    value={context.form.description}
                    onChange={(e) => context.handleDescriptionChange(e as any)}
                />
                <button type="submit">submit</button>
            </form>
            <button
                type="button"
                onClick={() =>
                    context.copyActivity({
                        id: 9,
                        name: 'copiable',
                        description: '',
                        start_time: '2026-01-01T00:00:00.000Z',
                        end_time: { Value: '', HasValue: false },
                        duration: 0,
                        ended_at: null,
                    })
                }
            >
                copy
            </button>
            <div data-testid="message">{context.message?.text ?? ''}</div>
            <div data-testid="error">{context.error ?? ''}</div>
            <div data-testid="entries">{context.data?.entries.items.length ?? 0}</div>
            <div data-testid="duration">
                {context.getCurrentDuration('2026-01-01T00:00:00.000Z')}
            </div>
        </div>
    );
};

describe('providers/activityDiaryProvider/index', () => {
    beforeEach(() => {
        jest.clearAllMocks();
        jest.spyOn(console, 'error').mockImplementation(() => {});

        mockGetActivityDiarySummary.mockResolvedValue({
            date: '2026-03-04',
            total_activities: 1,
            total_time_spent_seconds: 120,
        });
        mockGetActivityDiaryEntries.mockResolvedValue({
            items: [
                {
                    id: 1,
                    name: 'entry',
                    description: 'x',
                    start_time: '2026-03-04T00:00:00.000Z',
                    end_time: null,
                    duration: 1,
                    duration_formatted: '1s',
                },
            ],
            pagination: { page: 1, page_size: 10, has_next: false, has_prev: false },
        });
        mockCreateActivityDiaryEntry.mockResolvedValue({ id: 99 });
        mockDuplicateActivityDiaryEntry.mockResolvedValue({ id: 100 });

        mockUseQuery.mockImplementation((options: any) => {
            options.queryFn?.();
            return {
                data: {
                    date: '2026-03-04',
                    total_activities: 1,
                    total_time_spent_seconds: 120,
                },
                error: undefined,
                refetch: jest.fn(),
            };
        });

        mockUseInfiniteQuery.mockImplementation((options: any) => {
            options.queryFn?.({ pageParam: 1 });
            return {
                data: {
                    pages: [
                        {
                            items: [
                                {
                                    id: 1,
                                    name: 'entry',
                                    description: 'x',
                                    start_time: '2026-03-04T00:00:00.000Z',
                                    end_time: null,
                                    duration: 1,
                                    duration_formatted: '1s',
                                },
                            ],
                            pagination: {
                                page: 1,
                                page_size: 10,
                                has_next: false,
                                has_prev: false,
                            },
                        },
                    ],
                },
                error: null,
                isLoading: false,
                hasNextPage: false,
                isFetchingNextPage: false,
                fetchNextPage: jest.fn(),
                refetch: jest.fn(),
            };
        });

        mockUseMutation.mockImplementation((options: any) => ({
            mutate: (value: any) => {
                options.mutationFn?.(value);
                if (value === -1 || (typeof value === 'object' && value?.name === 'force-error')) {
                    options.onError?.(new Error('forced error'));
                    return;
                }
                options.onSuccess?.();
            },
        }));
    });

    afterEach(() => {
        jest.restoreAllMocks();
    });

    it('validates form and submits normalized payload', () => {
        render(
            <ActivityDiaryProvider>
                <Harness />
            </ActivityDiaryProvider>
        );

        fireEvent.change(screen.getByLabelText('name'), {
            target: { value: ' '.repeat(3) },
        });
        fireEvent.submit(screen.getByLabelText('diary-form'));
        expect(screen.getByTestId('message').textContent).toContain('não pode ficar vazio');

        fireEvent.change(screen.getByLabelText('name'), {
            target: { value: 'A'.repeat(201) },
        });
        fireEvent.submit(screen.getByLabelText('diary-form'));
        expect(screen.getByTestId('message').textContent).toContain('máximo 200');

        fireEvent.change(screen.getByLabelText('name'), {
            target: { value: 'ok' },
        });
        fireEvent.change(screen.getByLabelText('description'), {
            target: { value: 'd'.repeat(257) },
        });
        fireEvent.submit(screen.getByLabelText('diary-form'));
        expect(screen.getByTestId('message').textContent).toContain('máximo 256');
        expect(mockCreateActivityDiaryEntry).not.toHaveBeenCalled();

        fireEvent.change(screen.getByLabelText('name'), {
            target: { value: '  Revisão: código (v2)  ' },
        });
        fireEvent.change(screen.getByLabelText('description'), {
            target: { value: 'desc' },
        });
        fireEvent.submit(screen.getByLabelText('diary-form'));

        expect(mockEnqueueSnackbar).toHaveBeenCalledWith('Atividade adicionada com sucesso!', {
            variant: 'success',
        });
        expect(screen.getByLabelText('name')).toHaveValue('');
        expect(screen.getByLabelText('description')).toHaveValue('');
        expect(Number(screen.getByTestId('duration').textContent)).toBeGreaterThanOrEqual(0);
        expect(screen.getByTestId('entries')).toHaveTextContent('1');
        expect(mockCreateActivityDiaryEntry).toHaveBeenCalledWith({
            name: 'Revisão: código (v2)',
            description: 'desc',
        });
    });

    it('copies activity and handles mutation errors', () => {
        mockUseMutation.mockImplementation((options: any) => ({
            mutate: (value: any) => {
                options.mutationFn?.(value);
                if (typeof value === 'number') {
                    options.onError?.(new Error('copy error'));
                    return;
                }
                options.onError?.(new Error('create error'));
            },
        }));

        render(
            <ActivityDiaryProvider>
                <Harness />
            </ActivityDiaryProvider>
        );

        fireEvent.change(screen.getByLabelText('name'), {
            target: { value: 'ValidName' },
        });
        fireEvent.submit(screen.getByLabelText('diary-form'));
        fireEvent.click(screen.getByRole('button', { name: 'copy' }));

        expect(mockEnqueueSnackbar).toHaveBeenCalledWith('Erro ao adicionar atividade.', {
            variant: 'error',
        });
        expect(mockEnqueueSnackbar).toHaveBeenCalledWith('Erro ao duplicar atividade.', {
            variant: 'error',
        });
    });

    it('exposes query error message when data fetch fails', () => {
        mockUseQuery.mockImplementation(({ queryFn }: any) => {
            queryFn?.();
            return {
                data: undefined,
                error: new Error('summary down'),
                refetch: jest.fn(),
            };
        });
        mockUseInfiniteQuery.mockReturnValue({
            data: undefined,
            error: new Error('list down'),
            isLoading: false,
            hasNextPage: false,
            isFetchingNextPage: false,
            fetchNextPage: jest.fn(),
            refetch: jest.fn(),
        });

        render(
            <ActivityDiaryProvider>
                <Harness />
            </ActivityDiaryProvider>
        );

        expect(screen.getByTestId('error')).toHaveTextContent('list down');
    });

    it('flattens pages, requests the next page and reloads the list through the context', () => {
        const fetchNextPage = jest.fn();
        const refetch = jest.fn();
        const entry = (id: number) => ({
            id,
            name: `entry-${id}`,
            description: '',
            start_time: '2026-03-04T00:00:00.000Z',
            end_time: null,
            duration: 1,
            duration_formatted: '1s',
        });
        mockUseInfiniteQuery.mockImplementation((options: any) => {
            expect(
                options.getNextPageParam({ items: [], pagination: { page: 2, has_next: true } })
            ).toBe(3);
            expect(
                options.getNextPageParam({ items: [], pagination: { page: 2, has_next: false } })
            ).toBeUndefined();
            expect(mockGetActivityDiaryEntries).not.toHaveBeenCalledWith(
                expect.objectContaining({ page: 2 })
            );
            options.queryFn({ pageParam: 2 });
            return {
                data: {
                    pages: [
                        { items: [entry(1)], pagination: { page: 1, has_next: true } },
                        { items: [entry(2)], pagination: { page: 2, has_next: false } },
                    ],
                },
                error: null,
                isLoading: false,
                hasNextPage: true,
                isFetchingNextPage: false,
                fetchNextPage,
                refetch,
            };
        });

        const Consumer = () => {
            const context = useActivityDiary();
            return (
                <div>
                    <span data-testid="flattened">{context.data?.entries.items.length}</span>
                    <button onClick={context.loadMoreEntries}>more</button>
                    <button onClick={context.reloadEntries}>reload</button>
                </div>
            );
        };

        render(
            <ActivityDiaryProvider>
                <Consumer />
            </ActivityDiaryProvider>
        );

        expect(screen.getByTestId('flattened')).toHaveTextContent('2');
        expect(mockGetActivityDiaryEntries).toHaveBeenCalledWith({
            page: 2,
            pageSize: 20,
            dateFrom: toDiaryDayKey(new Date()),
            dateTo: toDiaryDayKey(new Date()),
        });
        fireEvent.click(screen.getByRole('button', { name: 'more' }));
        fireEvent.click(screen.getByRole('button', { name: 'reload' }));
        expect(fetchNextPage).toHaveBeenCalled();
        expect(refetch).toHaveBeenCalled();
    });
});
