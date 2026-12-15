package de.ciba.backend.permission.application

import de.ciba.backend.permission.GetPermissionsUseCase
import de.ciba.backend.permission.PermissionLookupException
import de.ciba.backend.permission.Permissions
import de.ciba.backend.permission.SetPermissionsUseCase
import de.ciba.backend.permission.application.port.outbound.PermissionStore
import org.springframework.cache.annotation.CacheEvict
import org.springframework.cache.annotation.Cacheable
import org.springframework.stereotype.Service

/**
 * Reads and sets permissions; results are cached in the cache [CACHE] per user id. Setting
 * evicts the entry before the store changes: Redis writes cache entries asynchronously, but an
 * eviction before the call is immediate, so the next read sees the new permissions.
 */
@Service
class PermissionService(
    private val store: PermissionStore,
) : GetPermissionsUseCase,
    SetPermissionsUseCase {
    @Cacheable(CACHE, key = "#userId")
    override fun getPermissions(userId: String): Permissions {
        requireUserId(userId)
        return Permissions(store.findPermissions(userId), userId)
    }

    @CacheEvict(CACHE, key = "#userId", beforeInvocation = true)
    override fun setPermissions(userId: String, permissions: List<String>): Permissions {
        requireUserId(userId)
        store.savePermissions(userId, permissions)
        return Permissions(permissions.toList(), userId)
    }

    private fun requireUserId(userId: String) {
        if (userId.isBlank()) {
            throw PermissionLookupException("user id is blank")
        }
    }

    companion object {
        const val CACHE = "permissions"
    }
}
