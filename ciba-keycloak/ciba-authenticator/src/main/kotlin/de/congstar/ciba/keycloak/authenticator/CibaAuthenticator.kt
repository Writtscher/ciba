package de.congstar.ciba.keycloak.authenticator

import org.keycloak.authentication.AuthenticationFlowContext
import org.keycloak.authentication.Authenticator
import org.keycloak.models.GroupModel
import org.keycloak.models.KeycloakSession
import org.keycloak.models.RealmModel
import org.keycloak.models.UserModel
import org.keycloak.models.utils.KeycloakModelUtils

/**
 * Shows the CIBA page to users who are members of the configured group (including its subgroups).
 * Every other user, and every user while no group is configured, passes the step unchanged.
 */
class CibaAuthenticator(
    private val findGroupByPath: (KeycloakSession, RealmModel, String) -> GroupModel? = KeycloakModelUtils::findGroupByPath,
) : Authenticator {

    override fun authenticate(context: AuthenticationFlowContext) {
        if (isInCibaGroup(context)) {
            context.challenge(
                context
                    .form()
                    .createForm(TEMPLATE),
            )
        } else {
            context.success()
        }
    }

    override fun action(context: AuthenticationFlowContext) {
        context.success()
    }

    override fun requiresUser(): Boolean = true

    override fun configuredFor(session: KeycloakSession, realm: RealmModel, user: UserModel): Boolean = true

    override fun setRequiredActions(session: KeycloakSession, realm: RealmModel, user: UserModel) = Unit

    override fun close() = Unit

    companion object {
        const val GROUP_CONFIG_KEY = "ciba.group"
        const val TEMPLATE = "ciba-authenticator.ftl"
    }

    private fun isInCibaGroup(context: AuthenticationFlowContext): Boolean {
        val groupPath = context
            .authenticatorConfig
            ?.config
            ?.get(GROUP_CONFIG_KEY)
            ?.takeIf { it.isNotBlank() }
            ?: return false
        val group = findGroupByPath(context.session, context.realm, groupPath) ?: return false
        return context.user.isMemberOf(group)
    }
}
