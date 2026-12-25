# Baseline: documents-management

Recorded by T2 on 2026-12-25, on `main` at `c07c65f`, before any change to a service.

- `scripts/check.sh` passed.
- `make -C src/services/go/api integration-test` passed.

## Tests
The project check skips the tests that need Postgres or OpenFGA (`TestIntegration*`).

`src/services/go/api`:

- `api`: TestLayerImports, TestAdminRule, TestCheckRejectsViolations, TestServiceAndHandlerReturnApplicationErrors, TestBareErrorRule
- `api/cmd/api`: TestLoadConfig, TestContractRoutes, TestContractResponsesHaveNoSecrets, TestSecretFieldsCatchesNestedViolation, TestMainExitsCleanlyOnASignal, TestMainASecondSignalEndsADrain, TestSayHelloIsGone, TestHealthStays, TestServeStopsWithACallInFlight, TestServeReturnsAListenerFailure, TestSignInEndToEnd, TestSignInConcurrentWrongPasswords, TestSignInStoreDown, TestListTenantsEndToEnd, TestGetTenantEndToEnd, TestListUsersEndToEnd, TestGetUserEndToEnd, TestCreateUserEndToEnd, TestEditUserEndToEnd, TestUserRPCsWithoutAVerdict, TestServerLogsACall, TestServerAnswersWithAnErrorCode, TestCreateTenantEndToEnd, TestRenameTenantEndToEnd, TestSetTenantAssistantEndToEnd, TestSuspendTenantEndToEnd, TestReactivateTenantEndToEnd, TestDeleteTenantEndToEnd, TestListTenantMembersEndToEnd, TestAddMemberEndToEnd, TestChangeMemberRoleEndToEnd, TestRemoveMemberEndToEnd, TestGrantPlatformAdminEndToEnd, TestRevokePlatformAdminEndToEnd, TestDeactivateUserEndToEnd, TestReactivateUserEndToEnd
- `api/cmd/fga-load`: TestMainStopsTheLoadOnASignal, TestLoadConfig
- `api/cmd/fga-setup`: TestHelpNeedsNoSettings, TestLoadConfig, TestTokenSecretIsKept, TestWriteEnvFile
- `api/internal/apperror`: TestGRPCStatus, TestError, TestIs, TestStackPointsAtWithCause, TestNoStackWithoutACause
- `api/internal/handler/grpc`: TestSignIn
- `api/internal/handler/grpc/admin`: TestInputRules, TestAddMember, TestChangeMemberRole, TestRemoveMember, TestGrantPlatformAdmin, TestRevokePlatformAdmin, TestListTenants, TestGetTenant, TestCreateTenant, TestRenameTenant, TestSetTenantAssistant, TestSuspendTenant, TestReactivateTenant, TestDeleteTenant, TestListTenantMembers, TestListUsersHandler, TestGetUserHandler, TestCreateUserHandler, TestEditUserHandler, TestDeactivateUserHandler, TestReactivateUserHandler
- `api/internal/handler/grpc/admin/mapper`: TestMappersLowerCaseIDs, TestToMemberAdderInput, TestToMemberRoleChangerInput, TestToMemberRemoverInput, TestToMemberListerInput, TestToListTenantMembersResponse, TestToAddMemberResponse, TestToChangeMemberRoleResponse, TestToPlatformAdminGranterInput, TestToGrantPlatformAdminResponse, TestToPlatformAdminRevokerInput, TestToRevokePlatformAdminResponse, TestToTenantListerInput, TestToListTenantsResponse, TestToTenantViewerInput, TestToGetTenantResponse, TestToTenantCreatorInput, TestToCreateTenantResponse, TestToTenantRenamerInput, TestToRenameTenantResponse, TestToTenantAssistantSetterInput, TestToSetTenantAssistantResponse, TestToTenantSuspenderInput, TestToSuspendTenantResponse, TestToTenantReactivatorInput, TestToReactivateTenantResponse, TestToTenantDeleterInput, TestToUserListerInput, TestToListUsersResponse, TestToUserViewerInput, TestToGetUserResponse, TestToUserCreatorInput, TestToCreateUserResponse, TestToUserEditorInput, TestToEditUserResponse, TestToUserDeactivatorInput, TestToDeactivateUserResponse, TestToUserReactivatorInput, TestToReactivateUserResponse
- `api/internal/handler/grpc/helper`: TestClientAddress, TestBearerToken, TestStructValidator, TestStructValidator_ErrorDoesNotEchoValue, TestStructValidator_NonStructIsNotInvalidInput
- `api/internal/handler/grpc/mapper`: TestToPasswordSignInInput, TestToSignInResponse
- `api/internal/handler/interceptor`: TestRequestLogInterceptor, TestRequestLogInterceptorMakesARequestID, TestResponseLogInterceptor, TestErrorInterceptor
- `api/internal/infrastructure/argon2`: TestPasswordVerifier, TestPasswordVerifierRefusesWhenBusy, TestPasswordVerifierCancelled, TestPasswordVerifierDummyHashCost, TestPasswordHash, TestPasswordHashWaitsForASlot
- `api/internal/infrastructure/jwt`: TestIssueToken, TestVerifyToken
- `api/internal/infrastructure/memory`: TestSignInLimiter, TestSignInLimiterConcurrentAttempts
- `api/internal/infrastructure/openfga`: TestFormat, TestAccessCheckerRequest, TestAccessCheckerDeadline, TestIntegrationTwoStoresOfOneName, TestIntegrationSplitChangeSendsDeletesFirst, TestIntegrationAccessWriter, TestIntegrationAccessChecker
- `api/internal/infrastructure/postgres`: TestIntegrationTenantWritersSerialize, TestIntegrationExclusiveAccessLockWaitsForShared, TestIntegrationUnknownAccessLockIsRefused, TestIntegrationUnitOfWork, TestIntegrationUnitOfWorkFailures, TestIntegrationCancelledUnitOfWorkReleasesItsLocks, TestIntegrationListAccessRecords, TestIntegrationFindUserByID, TestIntegrationUnitOfWorkCommitsAfterCancel, TestIntegrationTenantRepository, TestIntegrationFindTenant, TestIntegrationListUsers, TestIntegrationViewUser, TestIntegrationCreateUser, TestIntegrationRenameUser, TestIntegrationUserMembershipsOrderAndStatus, TestIntegrationRenameDeactivatedUser, TestIntegrationSetUserStatus
- `api/internal/infrastructure/slog`: TestRecord
- `api/internal/service`: TestAccessLoader, TestPasswordSignIn
- `api/internal/service/admin`: TestAddMember, TestChangeMemberRole, TestRemoveMember, TestListTenantMembers, TestGrantPlatformAdmin, TestRevokePlatformAdmin, TestDeactivateUser, TestReactivateUser, TestRenameTenant, TestSetTenantAssistant, TestSuspendTenant, TestReactivateTenant, TestDeleteTenant, TestCreateTenant, TestListTenants, TestGetTenant, TestCreateUser, TestEditUser, TestListUsers, TestGetUser
- `api/internal/service/helper`: TestAccessTuples, TestAccessWriteGuard, TestAccessWriteGuardWritesWhenTheCallerGoesAway, TestDecodePageToken, TestPermissionAuthorizer, TestPermissionAuthorizerConfirm
- `api/migrations`: TestIntegrationUpDownUp, TestIntegrationSeedTwiceChangesNothing, TestIntegrationConstraints, TestIntegrationQueriesUseIndexes
- `api/openfga`: TestIntegrationModelChecks, TestIntegrationRequestWithoutKeyIsRefused, TestModelHoldsTheListedKeys
- `api/tests/integration`: TestIntegrationLoadInPages, TestIntegrationLoad, TestIntegrationLoadDoesNotRestoreARevokedTuple, TestIntegrationLoadAfterAFailedWrite, TestIntegrationLoadWithWrongKeyFails, TestIntegrationSetupTwice, TestIntegrationSetupWithWrongKeyWritesNothing, TestIntegrationMembers, TestIntegrationLastTenantAdminConcurrent, TestIntegrationAddMemberConcurrent, TestIntegrationUpperCaseIDs, TestIntegrationGrantPlatformAdmin, TestIntegrationRevokePlatformAdmin, TestIntegrationLastPlatformAdminConcurrent, TestIntegrationDeactivateUser, TestIntegrationLastPlatformAdminSelfConcurrent, TestIntegrationLostRightWhileWaiting, TestIntegrationGrantRevokeConcurrent, TestIntegrationPlatformAdminWriteFailureRollsBack, TestIntegrationSignIn, TestIntegrationListTenants, TestIntegrationListTenantsFailures, TestIntegrationGetTenant, TestIntegrationCreateTenant, TestIntegrationWriteFailureRollsBack, TestIntegrationRenameTenant, TestIntegrationSetTenantAssistant, TestIntegrationSuspendReactivateDeleteTenant, TestIntegrationSuspendReactivateConcurrent, TestIntegrationListUsers, TestIntegrationGetUser, TestIntegrationCreateUserConcurrent, TestIntegrationCreateUser, TestIntegrationEditUser

`src/services/go/gateway`:

- `gateway`: TestImports, TestViolationRejects
- `gateway/cmd/gateway`: TestAdminRoutesEndToEnd, TestEveryRouteEndToEnd, TestOnlyAuthorizationIsForwarded, TestAPIMetadataStaysBehindTheGateway, TestAPIDownIsGeneric, TestMainExitsCleanlyOnASignal, TestMainASecondSignalEndsADrain, TestServeStopsWithARequestInFlight, TestServeReturnsAListenerFailure, TestSignInEndToEnd, TestSignInReachesAPIWithTheClientAddress, TestLoadConfig, TestBuildSetsReadHeaderTimeout
- `gateway/internal/handler/http/helper`: TestHandleErrorKeepsTheErrorCode, TestHandleError, TestDropHeader

`src/services/frontend/admin`:

- src/App.test.tsx > the home page lists the tenants of the API
- src/App.test.tsx > an unknown address goes to the home page
- src/App.test.tsx > the home page says when there are more tenants than it shows
- src/layout/AdminLayout.test.tsx > the menu highlights the section in the address
- src/layout/AdminLayout.test.tsx > a wide screen shows the menu without a menu button
- src/layout/AdminLayout.test.tsx > a narrow screen keeps the menu closed until its button opens it
- src/layout/AdminLayout.test.tsx > the menu leads to the platform admins
- src/pages/PlatformAdminsPage.test.tsx > lists the platform admins with their status
- src/pages/PlatformAdminsPage.test.tsx > grants the role to a picked user and reads the list again
- src/pages/PlatformAdminsPage.test.tsx > a refused grant says why
- src/pages/PlatformAdminsPage.test.tsx > revoking asks first, then reads the list again
- src/pages/PlatformAdminsPage.test.tsx > the last admin stays and the message is shown
- src/pages/PlatformAdminsPage.test.tsx > after revoking oneself the page says not allowed and offers no change
- src/pages/PlatformAdminsPage.test.tsx > walks the pages, and reads from the first one again after a change
- src/pages/SignInPage.test.tsx > without a token %s shows the sign-in page
- src/pages/SignInPage.test.tsx > signing in keeps the token and opens the home page, signing out drops it
- src/pages/SignInPage.test.tsx > a %i shows a message and keeps the form
- src/pages/SignInPage.test.tsx > with a token the sign-in address shows the home page
- src/pages/SignInPage.test.tsx > the button is disabled while the request runs and enabled after a failure
- src/pages/SignInPage.test.tsx > an empty form asks for both fields and calls nothing
- src/pages/TenantPage.test.tsx > shows the tenant
- src/pages/TenantPage.test.tsx > an unknown tenant (%i) is not found
- src/pages/TenantPage.test.tsx > who may not see tenants is told so, with no action
- src/pages/TenantPage.test.tsx > renames the tenant
- src/pages/TenantPage.test.tsx > switches the assistant, and keeps it when refused
- src/pages/TenantPage.test.tsx > suspends after a confirmation, then reactivates
- src/pages/TenantPage.test.tsx > deletes only after the name is typed, and returns to the list
- src/pages/TenantPage.test.tsx > a refused delete keeps the dialog with the message
- src/pages/TenantPage.test.tsx > lists the members with their role, a custom one included, and walks the pages
- src/pages/TenantPage.test.tsx > adds a member and reads the counts again
- src/pages/TenantPage.test.tsx > says that a user is already a member
- src/pages/TenantPage.test.tsx > changes a role, offering only the built-in ones
- src/pages/TenantPage.test.tsx > a refused role change shows why and keeps the role
- src/pages/TenantPage.test.tsx > removes a member only after a confirmation
- src/pages/TenantPage.test.tsx > a refused removal shows why and keeps the member
- src/pages/TenantsPage.test.tsx > lists the tenants with their status and counts
- src/pages/TenantsPage.test.tsx > walks the pages forward and back
- src/pages/TenantsPage.test.tsx > filtering by status starts at the first page
- src/pages/TenantsPage.test.tsx > says so when there is no tenant
- src/pages/TenantsPage.test.tsx > a user who is not a platform admin sees not allowed and no rows
- src/pages/TenantsPage.test.tsx > a failure shows the message and can be tried again
- src/pages/TenantsPage.test.tsx > a refused token returns to sign-in
- src/pages/TenantsPage.test.tsx > shows a spinner, and not the empty message, until the answer comes
- src/pages/TenantsPage.test.tsx > creates a tenant with its first admin and loads the list again
- src/pages/TenantsPage.test.tsx > a refused tenant keeps the form and shows the message
- src/pages/TenantsPage.test.tsx > a deactivated user cannot be picked as the first admin
- src/pages/TenantsPage.test.tsx > who may not list tenants is offered no new one
- src/pages/UserPage.test.tsx > shows the user with their tenants and roles
- src/pages/UserPage.test.tsx > renaming sends the new name and shows it
- src/pages/UserPage.test.tsx > a refused rename says so and keeps the old name
- src/pages/UserPage.test.tsx > an answer of %i says the user is not found
- src/pages/UserPage.test.tsx > a user who is not a platform admin sees not allowed and no data
- src/pages/UserPage.test.tsx > deactivating asks first and shows the new status
- src/pages/UserPage.test.tsx > the last admin stays active and the message is shown
- src/pages/UserPage.test.tsx > reactivating shows the user as active
- src/pages/UserPage.test.tsx > a refused reactivation says so
- src/pages/UsersPage.test.tsx > lists the users with their status and role
- src/pages/UsersPage.test.tsx > walks the pages, and a search starts at the first one
- src/pages/UsersPage.test.tsx > says so when nobody is found
- src/pages/UsersPage.test.tsx > a user who is not a platform admin sees not allowed and no rows
- src/pages/UsersPage.test.tsx > a failure shows the message and can be tried again
- src/pages/UsersPage.test.tsx > creating a user opens their page
- src/pages/UsersPage.test.tsx > a taken username shows the message and keeps the form
- src/pages/UsersPage.test.tsx > the form holds values outside the length limits back
- src/api/client.test.ts > sends the token and the JSON body
- src/api/client.test.ts > sends no token when none is kept
- src/api/client.test.ts > turns an error answer into its status and message
- src/api/client.test.ts > reads the error code from the ErrorInfo detail
- src/api/client.test.ts > gives a readable message for a server error or an answer that is not JSON
- src/api/client.test.ts > says so when the server cannot be reached
- src/api/client.test.ts > a 401 drops the token that was sent
- src/api/client.test.ts > a late 401 keeps the token of a newer sign-in
- src/api/client.test.ts > a 403 keeps the token
