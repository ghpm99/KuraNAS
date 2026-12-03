import { useQuery } from '@tanstack/react-query';
import { useEffect, useState } from 'react';
import { getActivityDiaryNames } from '@/service/activityDiary';

export const ACTIVITY_NAME_SUGGESTION_DELAY_MS = 250;

const NO_SUGGESTIONS: string[] = [];

const useActivityNameSuggestions = (typedName: string): string[] => {
    const [searchedName, setSearchedName] = useState(typedName.trim());

    useEffect(() => {
        const searchTimer = setTimeout(
            () => setSearchedName(typedName.trim()),
            ACTIVITY_NAME_SUGGESTION_DELAY_MS
        );
        return () => clearTimeout(searchTimer);
    }, [typedName]);

    const { data: suggestedNames } = useQuery({
        queryKey: ['activity-diary-names', searchedName],
        queryFn: () => getActivityDiaryNames(searchedName),
        staleTime: 30_000,
        placeholderData: (previousNames) => previousNames,
    });

    return suggestedNames ?? NO_SUGGESTIONS;
};

export default useActivityNameSuggestions;
