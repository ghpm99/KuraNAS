import { fireEvent, render, screen } from '@testing-library/react';
import FileViewerToolbar from './fileViewerToolbar';

const mockUseFile = jest.fn();
const mockHandleSelectItem = jest.fn();

jest.mock('notistack', () => ({
    useSnackbar: () => ({ enqueueSnackbar: jest.fn() }),
}));
jest.mock('@/features/files/providers/fileProvider/fileContext', () => ({
    __esModule: true,
    default: () => mockUseFile(),
}));
jest.mock('@/components/i18n/provider/i18nContext', () => ({
    __esModule: true,
    default: () => ({
        t: (key: string, options?: Record<string, string>) =>
            options ? `${key}:${options.position}/${options.total}` : key,
    }),
}));

const createFile = (id: number) =>
    ({
        id,
        name: `f${id}.txt`,
        path: `/docs/f${id}.txt`,
        parent_path: '/docs',
        type: 2,
        format: '.txt',
        size: 1,
    }) as any;

describe('FileViewerToolbar', () => {
    beforeEach(() => {
        jest.clearAllMocks();
        mockUseFile.mockReturnValue({ files: [], handleSelectItem: mockHandleSelectItem });
    });

    it('shows the download button even without siblings', () => {
        render(<FileViewerToolbar file={createFile(2)} />);

        expect(screen.getByRole('button', { name: 'DOWNLOAD' })).toBeInTheDocument();
        expect(screen.queryByLabelText('FILE_VIEWER_NEXT')).not.toBeInTheDocument();
    });

    it('shows download and keeps sibling navigation working', () => {
        const siblings = [createFile(1), createFile(2), createFile(3)];
        mockUseFile.mockReturnValue({
            files: [
                {
                    id: 100,
                    name: 'docs',
                    path: '/docs',
                    parent_path: '/',
                    type: 1,
                    file_children: siblings,
                },
            ],
            handleSelectItem: mockHandleSelectItem,
        });

        render(<FileViewerToolbar file={siblings[1]} />);
        fireEvent.click(screen.getByLabelText('FILE_VIEWER_NEXT'));

        expect(screen.getByRole('button', { name: 'DOWNLOAD' })).toBeInTheDocument();
        expect(mockHandleSelectItem).toHaveBeenCalledWith(siblings[2]);
    });
});
