import { useMemo } from 'react'
import { filterByBranch } from '../utils/treeFilter'

export function useBranchFilter(people, rootId, mode) {
    return useMemo(
        () => filterByBranch(people, rootId, mode),
        [people, rootId, mode],
    )
}
