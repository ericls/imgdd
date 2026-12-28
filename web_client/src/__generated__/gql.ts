/* eslint-disable */
import * as types from './graphql';
import { TypedDocumentNode as DocumentNode } from '@graphql-typed-document-node/core';

/**
 * Map of all GraphQL operations in the project.
 *
 * This map has several performance disadvantages:
 * 1. It is not tree-shakeable, so it will include all operations in the project.
 * 2. It is not minifiable, so the string of a GraphQL query will be multiple times inside the bundle.
 * 3. It does not support dead code elimination, so it will add unused operations.
 *
 * Therefore it is highly recommended to use the babel or swc plugin for production.
 * Learn more about it here: https://the-guild.dev/graphql/codegen/plugins/presets/preset-client#reducing-bundle-size
 */
type Documents = {
    "\n  fragment PublicAlbumImageFields on PublicAlbumImage {\n    caption\n    addedAt\n    number\n    beforeNumber\n    image {\n      id\n      url\n      name\n      nominalWidth\n      nominalHeight\n    }\n  }\n": typeof types.PublicAlbumImageFieldsFragmentDoc,
    "\n  query PublicAlbum($id: ID!) {\n    publicAlbum(id: $id) {\n      id\n      title\n      createdAt\n      imageCount\n      truncated\n      images {\n        ...PublicAlbumImageFields\n      }\n    }\n  }\n": typeof types.PublicAlbumDocument,
    "\n  query PublicAlbumImagesAfter($id: ID!, $number: Int!) {\n    publicAlbum(id: $id) {\n      id\n      imagesAfter(number: $number) {\n        truncated\n        images {\n          ...PublicAlbumImageFields\n        }\n      }\n    }\n  }\n": typeof types.PublicAlbumImagesAfterDocument,
    "\nmutation createUserWithOrganization($input: CreateUserWithOrganizationInput!) {\n  createUserWithOrganization(\n    input: $input\n  ) {\n    viewer {\n      id\n      organizationUser {\n        id\n        user {\n          id\n          email\n          name\n        }\n      }\n    }\n  }\n}\n": typeof types.CreateUserWithOrganizationDocument,
    "\nmutation authenticate($email: String!, $password: String!) {\n  authenticate(email: $email, password: $password) {\n    viewer {\n      id\n      organizationUser {\n        id\n        user {\n          id\n          email\n          name\n        }\n      }\n    }\n  }\n}\n": typeof types.AuthenticateDocument,
    "\nmutation sendResetPasswordEmail($input: SendResetPasswordEmailInput!) {\n  sendResetPasswordEmail(input: $input) {\n    success\n  }\n}\n": typeof types.SendResetPasswordEmailDocument,
    "\nmutation resetPassword($input: ResetPasswordInput!) {\n  resetPassword(input: $input) {\n    success\n  }\n}\n": typeof types.ResetPasswordDocument,
    "\n  query ListAlbums(\n    $filters: AlbumFilterInput\n    $after: String\n    $first: Int!\n    $withIdentifier: Boolean!\n  ) {\n    viewer {\n      id\n      albums(filters: $filters, after: $after, first: $first) {\n        albums {\n          id\n          identifier @include(if: $withIdentifier)\n          title\n          createdAt\n          imageCount\n          createdBy {\n            id\n            user {\n              id\n              email\n            }\n          }\n        }\n        hasNextPage\n        endCursor\n      }\n    }\n  }\n": typeof types.ListAlbumsDocument,
    "\n  query ImagesQuery(\n    $orderBy: ImageOrderByInput\n    $filters: ImageFilterInput\n    $after: String\n    $before: String\n  ) {\n    viewer {\n      id\n      images(\n        orderBy: $orderBy\n        filters: $filters\n        after: $after\n        before: $before\n      ) {\n        pageInfo {\n          hasNextPage\n          hasPreviousPage\n          totalCount\n        }\n        edges {\n          cursor\n          node {\n            id\n            url\n            name\n            nominalWidth\n            nominalHeight\n            nominalByteSize\n            createdAt\n            parent {\n              id\n              name\n            }\n            createdBy {\n              id\n              user {\n                id\n                avatarUrl\n              }\n            }\n          }\n        }\n      }\n    }\n  }\n": typeof types.ImagesQueryDocument,
    "\n  mutation DeleteImage($input: DeleteImageInput!) {\n    deleteImage(input: $input) {\n      id\n    }\n  }\n": typeof types.DeleteImageDocument,
    "\n  fragment ImageDetailFields on Image {\n    id\n    url\n    name\n    identifier\n    nominalWidth\n    nominalHeight\n    MIMEType\n    createdAt\n    changes\n    createdBy {\n      id\n    }\n    lineage {\n      id\n      url\n      name\n      changes\n      createdAt\n    }\n  }\n": typeof types.ImageDetailFieldsFragmentDoc,
    "\n  fragment PublicImageDetailFields on PublicImage {\n    id\n    url\n    name\n    nominalWidth\n    nominalHeight\n    MIMEType\n    createdAt\n    viewerIsOwner\n  }\n": typeof types.PublicImageDetailFieldsFragmentDoc,
    "\n  query ImageDetail($id: ID!) {\n    viewer {\n      id\n      organizationUser {\n        id\n      }\n      image(id: $id) {\n        ...ImageDetailFields\n      }\n    }\n  }\n": typeof types.ImageDetailDocument,
    "\n  query PublicImageDetail($id: ID!) {\n    viewer {\n      id\n      organizationUser {\n        id\n      }\n    }\n    publicImage(id: $id) {\n      ...PublicImageDetailFields\n    }\n  }\n": typeof types.PublicImageDetailDocument,
    "\n  query ImageForEditor($id: ID!) {\n    viewer {\n      id\n      image(id: $id) {\n        id\n        url\n        name\n        identifier\n        nominalWidth\n        nominalHeight\n        MIMEType\n        parent {\n          id\n          name\n        }\n        changes\n      }\n    }\n  }\n": typeof types.ImageForEditorDocument,
    "\n  mutation ApplyWatermark($input: ApplyWatermarkInput!) {\n    applyWatermark(input: $input) {\n      image {\n        id\n        url\n        name\n        identifier\n        nominalWidth\n        nominalHeight\n        nominalByteSize\n        MIMEType\n        parent {\n          id\n          name\n        }\n        changes\n      }\n    }\n  }\n": typeof types.ApplyWatermarkDocument,
    "\n  mutation ApplyBlur($input: ApplyBlurInput!) {\n    applyBlur(input: $input) {\n      image {\n        id\n        url\n        name\n        identifier\n        nominalWidth\n        nominalHeight\n        nominalByteSize\n        MIMEType\n        parent {\n          id\n          name\n        }\n        changes\n      }\n    }\n  }\n": typeof types.ApplyBlurDocument,
    "\nquery Auth {\n  viewer {\n    id\n    organizationUser {\n      id\n      user {\n        id\n        email\n        name\n      }\n    }\n    hasAdminAccess: hasPermission(permission: AdminAccess)\n    hasSiteOwnerAccess: hasPermission(permission: SiteOwnerAccess)\n    uploadLimitBytes\n  }\n}\n": typeof types.AuthDocument,
    "\nmutation Logout {\n  logout {\n    viewer {\n    id\n    organizationUser {\n      id\n      user {\n        id\n        email\n        name\n      }\n    }\n    hasAdminAccess: hasPermission(permission: AdminAccess)\n    hasSiteOwnerAccess: hasPermission(permission: SiteOwnerAccess)\n    uploadLimitBytes\n  }\n  }\n}\n": typeof types.LogoutDocument,
    "\n  mutation CreateAlbum($input: CreateAlbumInput!) {\n    createAlbum(input: $input) {\n      id\n    }\n  }\n": typeof types.CreateAlbumDocument,
    "\n  query ManageAlbum($id: ID!, $afterNumber: Int!, $limit: Int!) {\n    viewer {\n      id\n      album(id: $id) {\n        id\n        identifier\n        title\n        createdAt\n        imageCount\n        viewerCanEdit\n        createdBy {\n          id\n          user {\n            id\n            email\n          }\n        }\n        images(afterNumber: $afterNumber, limit: $limit) {\n          images {\n            number\n            caption\n            addedAt\n            image {\n              id\n              url\n              name\n            }\n          }\n          hasMore\n        }\n      }\n    }\n  }\n": typeof types.ManageAlbumDocument,
    "\n  mutation UpdateAlbum($input: UpdateAlbumInput!) {\n    updateAlbum(input: $input) {\n      id\n      title\n    }\n  }\n": typeof types.UpdateAlbumDocument,
    "\n  mutation DeleteAlbum($input: DeleteAlbumInput!) {\n    deleteAlbum(input: $input) {\n      id\n    }\n  }\n": typeof types.DeleteAlbumDocument,
    "\n  mutation AddImagesToAlbum($input: AddImagesToAlbumInput!) {\n    addImagesToAlbum(input: $input) {\n      added\n    }\n  }\n": typeof types.AddImagesToAlbumDocument,
    "\n  mutation RemoveImagesFromAlbum($input: RemoveImagesFromAlbumInput!) {\n    removeImagesFromAlbum(input: $input) {\n      removed\n    }\n  }\n": typeof types.RemoveImagesFromAlbumDocument,
    "\n  mutation UpdateAlbumImageCaption($input: UpdateAlbumImageCaptionInput!) {\n    updateAlbumImageCaption(input: $input) {\n      number\n      caption\n    }\n  }\n": typeof types.UpdateAlbumImageCaptionDocument,
    "\n  query APIKeys {\n    viewer {\n      id\n      apiKeys {\n        id\n        name\n        keyPrefix\n        scope\n        expiresAt\n        expired\n        imageExpiresIn\n        createdAt\n        lastUsedAt\n      }\n    }\n  }\n": typeof types.ApiKeysDocument,
    "\n  mutation CreateAPIKey($input: CreateAPIKeyInput!) {\n    createAPIKey(input: $input) {\n      apiKey {\n        id\n      }\n      secret\n    }\n  }\n": typeof types.CreateApiKeyDocument,
    "\n  mutation RevokeAPIKey($input: RevokeAPIKeyInput!) {\n    revokeAPIKey(input: $input) {\n      id\n    }\n  }\n": typeof types.RevokeApiKeyDocument,
    "\nmutation StorageDefTableConnectivityCellMutation(\n    $input: checkStorageDefinitionConnectivityInput!\n  ) {\n    checkStorageDefinitionConnectivity(input: $input) {\n      ok\n      error\n    }\n  }\n": typeof types.StorageDefTableConnectivityCellMutationDocument,
    "\n  query ListStorageDef {\n    viewer {\n      id\n      storageDefinitions {\n        ...StorageDefinitionFragment\n      }\n    }\n  }\n": typeof types.ListStorageDefDocument,
    "\n  query GetStorageDef($id: ID!) {\n    viewer {\n      id\n      getStorageDefinition(id: $id) {\n        ...StorageDefinitionFragment\n      }\n    }\n  }\n": typeof types.GetStorageDefDocument,
    "\n  query OrgUserById($id: ID!) {\n    viewer {\n      id\n      organizationUserById(id: $id) {\n        id\n        user {\n          id\n          name\n          avatarUrl\n        }\n      }\n    }\n  }\n": typeof types.OrgUserByIdDocument,
    "\n  query ListUsers($limit: Int, $offset: Int, $search: String) {\n    viewer {\n      id\n      paginatedAllUsers(limit: $limit, offset: $offset, search: $search) {\n        nodes {\n          id\n          email\n          organizationUsers {\n            id\n            organization {\n              id\n              name\n            }\n          }\n        }\n        pageInfo {\n          totalCount\n          hasNextPage\n          hasPreviousPage\n        }\n      }\n    }\n  }\n": typeof types.ListUsersDocument,
    "\n  fragment StorageDefinitionFragment on StorageDefinition {\n    id\n    identifier\n    __typename\n    isEnabled\n    priority\n    config {\n      ... on S3StorageConfig {\n        __typename\n        bucket\n        endpoint\n        access\n        secret\n      }\n      ... on FSStorageConfig {\n        __typename\n        mediaRoot\n      }\n      ... on WebDAVStorageConfig {\n        __typename\n        url\n        username\n        password\n        pathPrefix\n      }\n      ... on IPFSMFSStorageConfig {\n        __typename\n        apiUrl\n        pathPrefix\n        pin\n      }\n    }\n  }\n": typeof types.StorageDefinitionFragmentFragmentDoc,
    "\n  mutation CreateStorageDef($input: createStorageDefinitionInput!) {\n    createStorageDefinition(input: $input) {\n      ...StorageDefinitionFragment\n    }\n  }\n": typeof types.CreateStorageDefDocument,
    "\n  mutation UpdateStorageDef($input: updateStorageDefinitionInput!) {\n    updateStorageDefinition(input: $input) {\n      ...StorageDefinitionFragment\n    }\n  }\n": typeof types.UpdateStorageDefDocument,
};
const documents: Documents = {
    "\n  fragment PublicAlbumImageFields on PublicAlbumImage {\n    caption\n    addedAt\n    number\n    beforeNumber\n    image {\n      id\n      url\n      name\n      nominalWidth\n      nominalHeight\n    }\n  }\n": types.PublicAlbumImageFieldsFragmentDoc,
    "\n  query PublicAlbum($id: ID!) {\n    publicAlbum(id: $id) {\n      id\n      title\n      createdAt\n      imageCount\n      truncated\n      images {\n        ...PublicAlbumImageFields\n      }\n    }\n  }\n": types.PublicAlbumDocument,
    "\n  query PublicAlbumImagesAfter($id: ID!, $number: Int!) {\n    publicAlbum(id: $id) {\n      id\n      imagesAfter(number: $number) {\n        truncated\n        images {\n          ...PublicAlbumImageFields\n        }\n      }\n    }\n  }\n": types.PublicAlbumImagesAfterDocument,
    "\nmutation createUserWithOrganization($input: CreateUserWithOrganizationInput!) {\n  createUserWithOrganization(\n    input: $input\n  ) {\n    viewer {\n      id\n      organizationUser {\n        id\n        user {\n          id\n          email\n          name\n        }\n      }\n    }\n  }\n}\n": types.CreateUserWithOrganizationDocument,
    "\nmutation authenticate($email: String!, $password: String!) {\n  authenticate(email: $email, password: $password) {\n    viewer {\n      id\n      organizationUser {\n        id\n        user {\n          id\n          email\n          name\n        }\n      }\n    }\n  }\n}\n": types.AuthenticateDocument,
    "\nmutation sendResetPasswordEmail($input: SendResetPasswordEmailInput!) {\n  sendResetPasswordEmail(input: $input) {\n    success\n  }\n}\n": types.SendResetPasswordEmailDocument,
    "\nmutation resetPassword($input: ResetPasswordInput!) {\n  resetPassword(input: $input) {\n    success\n  }\n}\n": types.ResetPasswordDocument,
    "\n  query ListAlbums(\n    $filters: AlbumFilterInput\n    $after: String\n    $first: Int!\n    $withIdentifier: Boolean!\n  ) {\n    viewer {\n      id\n      albums(filters: $filters, after: $after, first: $first) {\n        albums {\n          id\n          identifier @include(if: $withIdentifier)\n          title\n          createdAt\n          imageCount\n          createdBy {\n            id\n            user {\n              id\n              email\n            }\n          }\n        }\n        hasNextPage\n        endCursor\n      }\n    }\n  }\n": types.ListAlbumsDocument,
    "\n  query ImagesQuery(\n    $orderBy: ImageOrderByInput\n    $filters: ImageFilterInput\n    $after: String\n    $before: String\n  ) {\n    viewer {\n      id\n      images(\n        orderBy: $orderBy\n        filters: $filters\n        after: $after\n        before: $before\n      ) {\n        pageInfo {\n          hasNextPage\n          hasPreviousPage\n          totalCount\n        }\n        edges {\n          cursor\n          node {\n            id\n            url\n            name\n            nominalWidth\n            nominalHeight\n            nominalByteSize\n            createdAt\n            parent {\n              id\n              name\n            }\n            createdBy {\n              id\n              user {\n                id\n                avatarUrl\n              }\n            }\n          }\n        }\n      }\n    }\n  }\n": types.ImagesQueryDocument,
    "\n  mutation DeleteImage($input: DeleteImageInput!) {\n    deleteImage(input: $input) {\n      id\n    }\n  }\n": types.DeleteImageDocument,
    "\n  fragment ImageDetailFields on Image {\n    id\n    url\n    name\n    identifier\n    nominalWidth\n    nominalHeight\n    MIMEType\n    createdAt\n    changes\n    createdBy {\n      id\n    }\n    lineage {\n      id\n      url\n      name\n      changes\n      createdAt\n    }\n  }\n": types.ImageDetailFieldsFragmentDoc,
    "\n  fragment PublicImageDetailFields on PublicImage {\n    id\n    url\n    name\n    nominalWidth\n    nominalHeight\n    MIMEType\n    createdAt\n    viewerIsOwner\n  }\n": types.PublicImageDetailFieldsFragmentDoc,
    "\n  query ImageDetail($id: ID!) {\n    viewer {\n      id\n      organizationUser {\n        id\n      }\n      image(id: $id) {\n        ...ImageDetailFields\n      }\n    }\n  }\n": types.ImageDetailDocument,
    "\n  query PublicImageDetail($id: ID!) {\n    viewer {\n      id\n      organizationUser {\n        id\n      }\n    }\n    publicImage(id: $id) {\n      ...PublicImageDetailFields\n    }\n  }\n": types.PublicImageDetailDocument,
    "\n  query ImageForEditor($id: ID!) {\n    viewer {\n      id\n      image(id: $id) {\n        id\n        url\n        name\n        identifier\n        nominalWidth\n        nominalHeight\n        MIMEType\n        parent {\n          id\n          name\n        }\n        changes\n      }\n    }\n  }\n": types.ImageForEditorDocument,
    "\n  mutation ApplyWatermark($input: ApplyWatermarkInput!) {\n    applyWatermark(input: $input) {\n      image {\n        id\n        url\n        name\n        identifier\n        nominalWidth\n        nominalHeight\n        nominalByteSize\n        MIMEType\n        parent {\n          id\n          name\n        }\n        changes\n      }\n    }\n  }\n": types.ApplyWatermarkDocument,
    "\n  mutation ApplyBlur($input: ApplyBlurInput!) {\n    applyBlur(input: $input) {\n      image {\n        id\n        url\n        name\n        identifier\n        nominalWidth\n        nominalHeight\n        nominalByteSize\n        MIMEType\n        parent {\n          id\n          name\n        }\n        changes\n      }\n    }\n  }\n": types.ApplyBlurDocument,
    "\nquery Auth {\n  viewer {\n    id\n    organizationUser {\n      id\n      user {\n        id\n        email\n        name\n      }\n    }\n    hasAdminAccess: hasPermission(permission: AdminAccess)\n    hasSiteOwnerAccess: hasPermission(permission: SiteOwnerAccess)\n    uploadLimitBytes\n  }\n}\n": types.AuthDocument,
    "\nmutation Logout {\n  logout {\n    viewer {\n    id\n    organizationUser {\n      id\n      user {\n        id\n        email\n        name\n      }\n    }\n    hasAdminAccess: hasPermission(permission: AdminAccess)\n    hasSiteOwnerAccess: hasPermission(permission: SiteOwnerAccess)\n    uploadLimitBytes\n  }\n  }\n}\n": types.LogoutDocument,
    "\n  mutation CreateAlbum($input: CreateAlbumInput!) {\n    createAlbum(input: $input) {\n      id\n    }\n  }\n": types.CreateAlbumDocument,
    "\n  query ManageAlbum($id: ID!, $afterNumber: Int!, $limit: Int!) {\n    viewer {\n      id\n      album(id: $id) {\n        id\n        identifier\n        title\n        createdAt\n        imageCount\n        viewerCanEdit\n        createdBy {\n          id\n          user {\n            id\n            email\n          }\n        }\n        images(afterNumber: $afterNumber, limit: $limit) {\n          images {\n            number\n            caption\n            addedAt\n            image {\n              id\n              url\n              name\n            }\n          }\n          hasMore\n        }\n      }\n    }\n  }\n": types.ManageAlbumDocument,
    "\n  mutation UpdateAlbum($input: UpdateAlbumInput!) {\n    updateAlbum(input: $input) {\n      id\n      title\n    }\n  }\n": types.UpdateAlbumDocument,
    "\n  mutation DeleteAlbum($input: DeleteAlbumInput!) {\n    deleteAlbum(input: $input) {\n      id\n    }\n  }\n": types.DeleteAlbumDocument,
    "\n  mutation AddImagesToAlbum($input: AddImagesToAlbumInput!) {\n    addImagesToAlbum(input: $input) {\n      added\n    }\n  }\n": types.AddImagesToAlbumDocument,
    "\n  mutation RemoveImagesFromAlbum($input: RemoveImagesFromAlbumInput!) {\n    removeImagesFromAlbum(input: $input) {\n      removed\n    }\n  }\n": types.RemoveImagesFromAlbumDocument,
    "\n  mutation UpdateAlbumImageCaption($input: UpdateAlbumImageCaptionInput!) {\n    updateAlbumImageCaption(input: $input) {\n      number\n      caption\n    }\n  }\n": types.UpdateAlbumImageCaptionDocument,
    "\n  query APIKeys {\n    viewer {\n      id\n      apiKeys {\n        id\n        name\n        keyPrefix\n        scope\n        expiresAt\n        expired\n        imageExpiresIn\n        createdAt\n        lastUsedAt\n      }\n    }\n  }\n": types.ApiKeysDocument,
    "\n  mutation CreateAPIKey($input: CreateAPIKeyInput!) {\n    createAPIKey(input: $input) {\n      apiKey {\n        id\n      }\n      secret\n    }\n  }\n": types.CreateApiKeyDocument,
    "\n  mutation RevokeAPIKey($input: RevokeAPIKeyInput!) {\n    revokeAPIKey(input: $input) {\n      id\n    }\n  }\n": types.RevokeApiKeyDocument,
    "\nmutation StorageDefTableConnectivityCellMutation(\n    $input: checkStorageDefinitionConnectivityInput!\n  ) {\n    checkStorageDefinitionConnectivity(input: $input) {\n      ok\n      error\n    }\n  }\n": types.StorageDefTableConnectivityCellMutationDocument,
    "\n  query ListStorageDef {\n    viewer {\n      id\n      storageDefinitions {\n        ...StorageDefinitionFragment\n      }\n    }\n  }\n": types.ListStorageDefDocument,
    "\n  query GetStorageDef($id: ID!) {\n    viewer {\n      id\n      getStorageDefinition(id: $id) {\n        ...StorageDefinitionFragment\n      }\n    }\n  }\n": types.GetStorageDefDocument,
    "\n  query OrgUserById($id: ID!) {\n    viewer {\n      id\n      organizationUserById(id: $id) {\n        id\n        user {\n          id\n          name\n          avatarUrl\n        }\n      }\n    }\n  }\n": types.OrgUserByIdDocument,
    "\n  query ListUsers($limit: Int, $offset: Int, $search: String) {\n    viewer {\n      id\n      paginatedAllUsers(limit: $limit, offset: $offset, search: $search) {\n        nodes {\n          id\n          email\n          organizationUsers {\n            id\n            organization {\n              id\n              name\n            }\n          }\n        }\n        pageInfo {\n          totalCount\n          hasNextPage\n          hasPreviousPage\n        }\n      }\n    }\n  }\n": types.ListUsersDocument,
    "\n  fragment StorageDefinitionFragment on StorageDefinition {\n    id\n    identifier\n    __typename\n    isEnabled\n    priority\n    config {\n      ... on S3StorageConfig {\n        __typename\n        bucket\n        endpoint\n        access\n        secret\n      }\n      ... on FSStorageConfig {\n        __typename\n        mediaRoot\n      }\n      ... on WebDAVStorageConfig {\n        __typename\n        url\n        username\n        password\n        pathPrefix\n      }\n      ... on IPFSMFSStorageConfig {\n        __typename\n        apiUrl\n        pathPrefix\n        pin\n      }\n    }\n  }\n": types.StorageDefinitionFragmentFragmentDoc,
    "\n  mutation CreateStorageDef($input: createStorageDefinitionInput!) {\n    createStorageDefinition(input: $input) {\n      ...StorageDefinitionFragment\n    }\n  }\n": types.CreateStorageDefDocument,
    "\n  mutation UpdateStorageDef($input: updateStorageDefinitionInput!) {\n    updateStorageDefinition(input: $input) {\n      ...StorageDefinitionFragment\n    }\n  }\n": types.UpdateStorageDefDocument,
};

/**
 * The gql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 *
 *
 * @example
 * ```ts
 * const query = gql(`query GetUser($id: ID!) { user(id: $id) { name } }`);
 * ```
 *
 * The query argument is unknown!
 * Please regenerate the types.
 */
export function gql(source: string): unknown;

/**
 * The gql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function gql(source: "\n  fragment PublicAlbumImageFields on PublicAlbumImage {\n    caption\n    addedAt\n    number\n    beforeNumber\n    image {\n      id\n      url\n      name\n      nominalWidth\n      nominalHeight\n    }\n  }\n"): (typeof documents)["\n  fragment PublicAlbumImageFields on PublicAlbumImage {\n    caption\n    addedAt\n    number\n    beforeNumber\n    image {\n      id\n      url\n      name\n      nominalWidth\n      nominalHeight\n    }\n  }\n"];
/**
 * The gql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function gql(source: "\n  query PublicAlbum($id: ID!) {\n    publicAlbum(id: $id) {\n      id\n      title\n      createdAt\n      imageCount\n      truncated\n      images {\n        ...PublicAlbumImageFields\n      }\n    }\n  }\n"): (typeof documents)["\n  query PublicAlbum($id: ID!) {\n    publicAlbum(id: $id) {\n      id\n      title\n      createdAt\n      imageCount\n      truncated\n      images {\n        ...PublicAlbumImageFields\n      }\n    }\n  }\n"];
/**
 * The gql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function gql(source: "\n  query PublicAlbumImagesAfter($id: ID!, $number: Int!) {\n    publicAlbum(id: $id) {\n      id\n      imagesAfter(number: $number) {\n        truncated\n        images {\n          ...PublicAlbumImageFields\n        }\n      }\n    }\n  }\n"): (typeof documents)["\n  query PublicAlbumImagesAfter($id: ID!, $number: Int!) {\n    publicAlbum(id: $id) {\n      id\n      imagesAfter(number: $number) {\n        truncated\n        images {\n          ...PublicAlbumImageFields\n        }\n      }\n    }\n  }\n"];
/**
 * The gql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function gql(source: "\nmutation createUserWithOrganization($input: CreateUserWithOrganizationInput!) {\n  createUserWithOrganization(\n    input: $input\n  ) {\n    viewer {\n      id\n      organizationUser {\n        id\n        user {\n          id\n          email\n          name\n        }\n      }\n    }\n  }\n}\n"): (typeof documents)["\nmutation createUserWithOrganization($input: CreateUserWithOrganizationInput!) {\n  createUserWithOrganization(\n    input: $input\n  ) {\n    viewer {\n      id\n      organizationUser {\n        id\n        user {\n          id\n          email\n          name\n        }\n      }\n    }\n  }\n}\n"];
/**
 * The gql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function gql(source: "\nmutation authenticate($email: String!, $password: String!) {\n  authenticate(email: $email, password: $password) {\n    viewer {\n      id\n      organizationUser {\n        id\n        user {\n          id\n          email\n          name\n        }\n      }\n    }\n  }\n}\n"): (typeof documents)["\nmutation authenticate($email: String!, $password: String!) {\n  authenticate(email: $email, password: $password) {\n    viewer {\n      id\n      organizationUser {\n        id\n        user {\n          id\n          email\n          name\n        }\n      }\n    }\n  }\n}\n"];
/**
 * The gql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function gql(source: "\nmutation sendResetPasswordEmail($input: SendResetPasswordEmailInput!) {\n  sendResetPasswordEmail(input: $input) {\n    success\n  }\n}\n"): (typeof documents)["\nmutation sendResetPasswordEmail($input: SendResetPasswordEmailInput!) {\n  sendResetPasswordEmail(input: $input) {\n    success\n  }\n}\n"];
/**
 * The gql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function gql(source: "\nmutation resetPassword($input: ResetPasswordInput!) {\n  resetPassword(input: $input) {\n    success\n  }\n}\n"): (typeof documents)["\nmutation resetPassword($input: ResetPasswordInput!) {\n  resetPassword(input: $input) {\n    success\n  }\n}\n"];
/**
 * The gql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function gql(source: "\n  query ListAlbums(\n    $filters: AlbumFilterInput\n    $after: String\n    $first: Int!\n    $withIdentifier: Boolean!\n  ) {\n    viewer {\n      id\n      albums(filters: $filters, after: $after, first: $first) {\n        albums {\n          id\n          identifier @include(if: $withIdentifier)\n          title\n          createdAt\n          imageCount\n          createdBy {\n            id\n            user {\n              id\n              email\n            }\n          }\n        }\n        hasNextPage\n        endCursor\n      }\n    }\n  }\n"): (typeof documents)["\n  query ListAlbums(\n    $filters: AlbumFilterInput\n    $after: String\n    $first: Int!\n    $withIdentifier: Boolean!\n  ) {\n    viewer {\n      id\n      albums(filters: $filters, after: $after, first: $first) {\n        albums {\n          id\n          identifier @include(if: $withIdentifier)\n          title\n          createdAt\n          imageCount\n          createdBy {\n            id\n            user {\n              id\n              email\n            }\n          }\n        }\n        hasNextPage\n        endCursor\n      }\n    }\n  }\n"];
/**
 * The gql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function gql(source: "\n  query ImagesQuery(\n    $orderBy: ImageOrderByInput\n    $filters: ImageFilterInput\n    $after: String\n    $before: String\n  ) {\n    viewer {\n      id\n      images(\n        orderBy: $orderBy\n        filters: $filters\n        after: $after\n        before: $before\n      ) {\n        pageInfo {\n          hasNextPage\n          hasPreviousPage\n          totalCount\n        }\n        edges {\n          cursor\n          node {\n            id\n            url\n            name\n            nominalWidth\n            nominalHeight\n            nominalByteSize\n            createdAt\n            parent {\n              id\n              name\n            }\n            createdBy {\n              id\n              user {\n                id\n                avatarUrl\n              }\n            }\n          }\n        }\n      }\n    }\n  }\n"): (typeof documents)["\n  query ImagesQuery(\n    $orderBy: ImageOrderByInput\n    $filters: ImageFilterInput\n    $after: String\n    $before: String\n  ) {\n    viewer {\n      id\n      images(\n        orderBy: $orderBy\n        filters: $filters\n        after: $after\n        before: $before\n      ) {\n        pageInfo {\n          hasNextPage\n          hasPreviousPage\n          totalCount\n        }\n        edges {\n          cursor\n          node {\n            id\n            url\n            name\n            nominalWidth\n            nominalHeight\n            nominalByteSize\n            createdAt\n            parent {\n              id\n              name\n            }\n            createdBy {\n              id\n              user {\n                id\n                avatarUrl\n              }\n            }\n          }\n        }\n      }\n    }\n  }\n"];
/**
 * The gql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function gql(source: "\n  mutation DeleteImage($input: DeleteImageInput!) {\n    deleteImage(input: $input) {\n      id\n    }\n  }\n"): (typeof documents)["\n  mutation DeleteImage($input: DeleteImageInput!) {\n    deleteImage(input: $input) {\n      id\n    }\n  }\n"];
/**
 * The gql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function gql(source: "\n  fragment ImageDetailFields on Image {\n    id\n    url\n    name\n    identifier\n    nominalWidth\n    nominalHeight\n    MIMEType\n    createdAt\n    changes\n    createdBy {\n      id\n    }\n    lineage {\n      id\n      url\n      name\n      changes\n      createdAt\n    }\n  }\n"): (typeof documents)["\n  fragment ImageDetailFields on Image {\n    id\n    url\n    name\n    identifier\n    nominalWidth\n    nominalHeight\n    MIMEType\n    createdAt\n    changes\n    createdBy {\n      id\n    }\n    lineage {\n      id\n      url\n      name\n      changes\n      createdAt\n    }\n  }\n"];
/**
 * The gql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function gql(source: "\n  fragment PublicImageDetailFields on PublicImage {\n    id\n    url\n    name\n    nominalWidth\n    nominalHeight\n    MIMEType\n    createdAt\n    viewerIsOwner\n  }\n"): (typeof documents)["\n  fragment PublicImageDetailFields on PublicImage {\n    id\n    url\n    name\n    nominalWidth\n    nominalHeight\n    MIMEType\n    createdAt\n    viewerIsOwner\n  }\n"];
/**
 * The gql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function gql(source: "\n  query ImageDetail($id: ID!) {\n    viewer {\n      id\n      organizationUser {\n        id\n      }\n      image(id: $id) {\n        ...ImageDetailFields\n      }\n    }\n  }\n"): (typeof documents)["\n  query ImageDetail($id: ID!) {\n    viewer {\n      id\n      organizationUser {\n        id\n      }\n      image(id: $id) {\n        ...ImageDetailFields\n      }\n    }\n  }\n"];
/**
 * The gql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function gql(source: "\n  query PublicImageDetail($id: ID!) {\n    viewer {\n      id\n      organizationUser {\n        id\n      }\n    }\n    publicImage(id: $id) {\n      ...PublicImageDetailFields\n    }\n  }\n"): (typeof documents)["\n  query PublicImageDetail($id: ID!) {\n    viewer {\n      id\n      organizationUser {\n        id\n      }\n    }\n    publicImage(id: $id) {\n      ...PublicImageDetailFields\n    }\n  }\n"];
/**
 * The gql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function gql(source: "\n  query ImageForEditor($id: ID!) {\n    viewer {\n      id\n      image(id: $id) {\n        id\n        url\n        name\n        identifier\n        nominalWidth\n        nominalHeight\n        MIMEType\n        parent {\n          id\n          name\n        }\n        changes\n      }\n    }\n  }\n"): (typeof documents)["\n  query ImageForEditor($id: ID!) {\n    viewer {\n      id\n      image(id: $id) {\n        id\n        url\n        name\n        identifier\n        nominalWidth\n        nominalHeight\n        MIMEType\n        parent {\n          id\n          name\n        }\n        changes\n      }\n    }\n  }\n"];
/**
 * The gql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function gql(source: "\n  mutation ApplyWatermark($input: ApplyWatermarkInput!) {\n    applyWatermark(input: $input) {\n      image {\n        id\n        url\n        name\n        identifier\n        nominalWidth\n        nominalHeight\n        nominalByteSize\n        MIMEType\n        parent {\n          id\n          name\n        }\n        changes\n      }\n    }\n  }\n"): (typeof documents)["\n  mutation ApplyWatermark($input: ApplyWatermarkInput!) {\n    applyWatermark(input: $input) {\n      image {\n        id\n        url\n        name\n        identifier\n        nominalWidth\n        nominalHeight\n        nominalByteSize\n        MIMEType\n        parent {\n          id\n          name\n        }\n        changes\n      }\n    }\n  }\n"];
/**
 * The gql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function gql(source: "\n  mutation ApplyBlur($input: ApplyBlurInput!) {\n    applyBlur(input: $input) {\n      image {\n        id\n        url\n        name\n        identifier\n        nominalWidth\n        nominalHeight\n        nominalByteSize\n        MIMEType\n        parent {\n          id\n          name\n        }\n        changes\n      }\n    }\n  }\n"): (typeof documents)["\n  mutation ApplyBlur($input: ApplyBlurInput!) {\n    applyBlur(input: $input) {\n      image {\n        id\n        url\n        name\n        identifier\n        nominalWidth\n        nominalHeight\n        nominalByteSize\n        MIMEType\n        parent {\n          id\n          name\n        }\n        changes\n      }\n    }\n  }\n"];
/**
 * The gql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function gql(source: "\nquery Auth {\n  viewer {\n    id\n    organizationUser {\n      id\n      user {\n        id\n        email\n        name\n      }\n    }\n    hasAdminAccess: hasPermission(permission: AdminAccess)\n    hasSiteOwnerAccess: hasPermission(permission: SiteOwnerAccess)\n    uploadLimitBytes\n  }\n}\n"): (typeof documents)["\nquery Auth {\n  viewer {\n    id\n    organizationUser {\n      id\n      user {\n        id\n        email\n        name\n      }\n    }\n    hasAdminAccess: hasPermission(permission: AdminAccess)\n    hasSiteOwnerAccess: hasPermission(permission: SiteOwnerAccess)\n    uploadLimitBytes\n  }\n}\n"];
/**
 * The gql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function gql(source: "\nmutation Logout {\n  logout {\n    viewer {\n    id\n    organizationUser {\n      id\n      user {\n        id\n        email\n        name\n      }\n    }\n    hasAdminAccess: hasPermission(permission: AdminAccess)\n    hasSiteOwnerAccess: hasPermission(permission: SiteOwnerAccess)\n    uploadLimitBytes\n  }\n  }\n}\n"): (typeof documents)["\nmutation Logout {\n  logout {\n    viewer {\n    id\n    organizationUser {\n      id\n      user {\n        id\n        email\n        name\n      }\n    }\n    hasAdminAccess: hasPermission(permission: AdminAccess)\n    hasSiteOwnerAccess: hasPermission(permission: SiteOwnerAccess)\n    uploadLimitBytes\n  }\n  }\n}\n"];
/**
 * The gql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function gql(source: "\n  mutation CreateAlbum($input: CreateAlbumInput!) {\n    createAlbum(input: $input) {\n      id\n    }\n  }\n"): (typeof documents)["\n  mutation CreateAlbum($input: CreateAlbumInput!) {\n    createAlbum(input: $input) {\n      id\n    }\n  }\n"];
/**
 * The gql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function gql(source: "\n  query ManageAlbum($id: ID!, $afterNumber: Int!, $limit: Int!) {\n    viewer {\n      id\n      album(id: $id) {\n        id\n        identifier\n        title\n        createdAt\n        imageCount\n        viewerCanEdit\n        createdBy {\n          id\n          user {\n            id\n            email\n          }\n        }\n        images(afterNumber: $afterNumber, limit: $limit) {\n          images {\n            number\n            caption\n            addedAt\n            image {\n              id\n              url\n              name\n            }\n          }\n          hasMore\n        }\n      }\n    }\n  }\n"): (typeof documents)["\n  query ManageAlbum($id: ID!, $afterNumber: Int!, $limit: Int!) {\n    viewer {\n      id\n      album(id: $id) {\n        id\n        identifier\n        title\n        createdAt\n        imageCount\n        viewerCanEdit\n        createdBy {\n          id\n          user {\n            id\n            email\n          }\n        }\n        images(afterNumber: $afterNumber, limit: $limit) {\n          images {\n            number\n            caption\n            addedAt\n            image {\n              id\n              url\n              name\n            }\n          }\n          hasMore\n        }\n      }\n    }\n  }\n"];
/**
 * The gql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function gql(source: "\n  mutation UpdateAlbum($input: UpdateAlbumInput!) {\n    updateAlbum(input: $input) {\n      id\n      title\n    }\n  }\n"): (typeof documents)["\n  mutation UpdateAlbum($input: UpdateAlbumInput!) {\n    updateAlbum(input: $input) {\n      id\n      title\n    }\n  }\n"];
/**
 * The gql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function gql(source: "\n  mutation DeleteAlbum($input: DeleteAlbumInput!) {\n    deleteAlbum(input: $input) {\n      id\n    }\n  }\n"): (typeof documents)["\n  mutation DeleteAlbum($input: DeleteAlbumInput!) {\n    deleteAlbum(input: $input) {\n      id\n    }\n  }\n"];
/**
 * The gql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function gql(source: "\n  mutation AddImagesToAlbum($input: AddImagesToAlbumInput!) {\n    addImagesToAlbum(input: $input) {\n      added\n    }\n  }\n"): (typeof documents)["\n  mutation AddImagesToAlbum($input: AddImagesToAlbumInput!) {\n    addImagesToAlbum(input: $input) {\n      added\n    }\n  }\n"];
/**
 * The gql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function gql(source: "\n  mutation RemoveImagesFromAlbum($input: RemoveImagesFromAlbumInput!) {\n    removeImagesFromAlbum(input: $input) {\n      removed\n    }\n  }\n"): (typeof documents)["\n  mutation RemoveImagesFromAlbum($input: RemoveImagesFromAlbumInput!) {\n    removeImagesFromAlbum(input: $input) {\n      removed\n    }\n  }\n"];
/**
 * The gql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function gql(source: "\n  mutation UpdateAlbumImageCaption($input: UpdateAlbumImageCaptionInput!) {\n    updateAlbumImageCaption(input: $input) {\n      number\n      caption\n    }\n  }\n"): (typeof documents)["\n  mutation UpdateAlbumImageCaption($input: UpdateAlbumImageCaptionInput!) {\n    updateAlbumImageCaption(input: $input) {\n      number\n      caption\n    }\n  }\n"];
/**
 * The gql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function gql(source: "\n  query APIKeys {\n    viewer {\n      id\n      apiKeys {\n        id\n        name\n        keyPrefix\n        scope\n        expiresAt\n        expired\n        imageExpiresIn\n        createdAt\n        lastUsedAt\n      }\n    }\n  }\n"): (typeof documents)["\n  query APIKeys {\n    viewer {\n      id\n      apiKeys {\n        id\n        name\n        keyPrefix\n        scope\n        expiresAt\n        expired\n        imageExpiresIn\n        createdAt\n        lastUsedAt\n      }\n    }\n  }\n"];
/**
 * The gql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function gql(source: "\n  mutation CreateAPIKey($input: CreateAPIKeyInput!) {\n    createAPIKey(input: $input) {\n      apiKey {\n        id\n      }\n      secret\n    }\n  }\n"): (typeof documents)["\n  mutation CreateAPIKey($input: CreateAPIKeyInput!) {\n    createAPIKey(input: $input) {\n      apiKey {\n        id\n      }\n      secret\n    }\n  }\n"];
/**
 * The gql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function gql(source: "\n  mutation RevokeAPIKey($input: RevokeAPIKeyInput!) {\n    revokeAPIKey(input: $input) {\n      id\n    }\n  }\n"): (typeof documents)["\n  mutation RevokeAPIKey($input: RevokeAPIKeyInput!) {\n    revokeAPIKey(input: $input) {\n      id\n    }\n  }\n"];
/**
 * The gql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function gql(source: "\nmutation StorageDefTableConnectivityCellMutation(\n    $input: checkStorageDefinitionConnectivityInput!\n  ) {\n    checkStorageDefinitionConnectivity(input: $input) {\n      ok\n      error\n    }\n  }\n"): (typeof documents)["\nmutation StorageDefTableConnectivityCellMutation(\n    $input: checkStorageDefinitionConnectivityInput!\n  ) {\n    checkStorageDefinitionConnectivity(input: $input) {\n      ok\n      error\n    }\n  }\n"];
/**
 * The gql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function gql(source: "\n  query ListStorageDef {\n    viewer {\n      id\n      storageDefinitions {\n        ...StorageDefinitionFragment\n      }\n    }\n  }\n"): (typeof documents)["\n  query ListStorageDef {\n    viewer {\n      id\n      storageDefinitions {\n        ...StorageDefinitionFragment\n      }\n    }\n  }\n"];
/**
 * The gql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function gql(source: "\n  query GetStorageDef($id: ID!) {\n    viewer {\n      id\n      getStorageDefinition(id: $id) {\n        ...StorageDefinitionFragment\n      }\n    }\n  }\n"): (typeof documents)["\n  query GetStorageDef($id: ID!) {\n    viewer {\n      id\n      getStorageDefinition(id: $id) {\n        ...StorageDefinitionFragment\n      }\n    }\n  }\n"];
/**
 * The gql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function gql(source: "\n  query OrgUserById($id: ID!) {\n    viewer {\n      id\n      organizationUserById(id: $id) {\n        id\n        user {\n          id\n          name\n          avatarUrl\n        }\n      }\n    }\n  }\n"): (typeof documents)["\n  query OrgUserById($id: ID!) {\n    viewer {\n      id\n      organizationUserById(id: $id) {\n        id\n        user {\n          id\n          name\n          avatarUrl\n        }\n      }\n    }\n  }\n"];
/**
 * The gql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function gql(source: "\n  query ListUsers($limit: Int, $offset: Int, $search: String) {\n    viewer {\n      id\n      paginatedAllUsers(limit: $limit, offset: $offset, search: $search) {\n        nodes {\n          id\n          email\n          organizationUsers {\n            id\n            organization {\n              id\n              name\n            }\n          }\n        }\n        pageInfo {\n          totalCount\n          hasNextPage\n          hasPreviousPage\n        }\n      }\n    }\n  }\n"): (typeof documents)["\n  query ListUsers($limit: Int, $offset: Int, $search: String) {\n    viewer {\n      id\n      paginatedAllUsers(limit: $limit, offset: $offset, search: $search) {\n        nodes {\n          id\n          email\n          organizationUsers {\n            id\n            organization {\n              id\n              name\n            }\n          }\n        }\n        pageInfo {\n          totalCount\n          hasNextPage\n          hasPreviousPage\n        }\n      }\n    }\n  }\n"];
/**
 * The gql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function gql(source: "\n  fragment StorageDefinitionFragment on StorageDefinition {\n    id\n    identifier\n    __typename\n    isEnabled\n    priority\n    config {\n      ... on S3StorageConfig {\n        __typename\n        bucket\n        endpoint\n        access\n        secret\n      }\n      ... on FSStorageConfig {\n        __typename\n        mediaRoot\n      }\n      ... on WebDAVStorageConfig {\n        __typename\n        url\n        username\n        password\n        pathPrefix\n      }\n      ... on IPFSMFSStorageConfig {\n        __typename\n        apiUrl\n        pathPrefix\n        pin\n      }\n    }\n  }\n"): (typeof documents)["\n  fragment StorageDefinitionFragment on StorageDefinition {\n    id\n    identifier\n    __typename\n    isEnabled\n    priority\n    config {\n      ... on S3StorageConfig {\n        __typename\n        bucket\n        endpoint\n        access\n        secret\n      }\n      ... on FSStorageConfig {\n        __typename\n        mediaRoot\n      }\n      ... on WebDAVStorageConfig {\n        __typename\n        url\n        username\n        password\n        pathPrefix\n      }\n      ... on IPFSMFSStorageConfig {\n        __typename\n        apiUrl\n        pathPrefix\n        pin\n      }\n    }\n  }\n"];
/**
 * The gql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function gql(source: "\n  mutation CreateStorageDef($input: createStorageDefinitionInput!) {\n    createStorageDefinition(input: $input) {\n      ...StorageDefinitionFragment\n    }\n  }\n"): (typeof documents)["\n  mutation CreateStorageDef($input: createStorageDefinitionInput!) {\n    createStorageDefinition(input: $input) {\n      ...StorageDefinitionFragment\n    }\n  }\n"];
/**
 * The gql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function gql(source: "\n  mutation UpdateStorageDef($input: updateStorageDefinitionInput!) {\n    updateStorageDefinition(input: $input) {\n      ...StorageDefinitionFragment\n    }\n  }\n"): (typeof documents)["\n  mutation UpdateStorageDef($input: updateStorageDefinitionInput!) {\n    updateStorageDefinition(input: $input) {\n      ...StorageDefinitionFragment\n    }\n  }\n"];

export function gql(source: string) {
  return (documents as any)[source] ?? {};
}

export type DocumentType<TDocumentNode extends DocumentNode<any, any>> = TDocumentNode extends DocumentNode<  infer TType,  any>  ? TType  : never;