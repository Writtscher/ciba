package de.ciba.security.application

import de.ciba.security.application.port.inbound.GetPermissionsUseCase
import de.ciba.security.domain.PermissionLookupException
import de.ciba.security.domain.Permissions
import de.ciba.security.application.port.inbound.SetPermissionsUseCase
import de.ciba.security.application.port.outbound.PermissionStore
import org.springframework.cache.annotation.CacheEvict
import org.springframework.cache.annotation.Cacheable
import org.springframework.stereotype.Service

@Service
class PermissionService(
    private val store: PermissionStore,
) : GetPermissionsUseCase,
    SetPermissionsUseCase {
    @Cacheable(CACHE, key = "#userId")
    override fun getPermissions(userId: String): Permissions =
        Permissions(store.findPermissions(requireUserId(userId)), userId)

    @CacheEvict(CACHE, key = "#userId")
    override fun setPermissions(userId: String, permissions: List<String>): Permissions =
        store
            .savePermissions(requireUserId(userId), permissions)
            .let { Permissions(permissions.toList(), userId) }

    companion object {
        const val CACHE = "permissions"
    }

    private fun requireUserId(userId: String): String =
        userId.ifBlank { throw PermissionLookupException("Blank user id: [$userId]") }
}
