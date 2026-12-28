package awsworkspaces

import (
	"github.com/aws/aws-cdk-go/awscdk/v2"
)

// Properties for CfnDirectoryPropsMixin.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_workspaces as workspaces } from '@aws-cdk/cfn-property-mixins';
//   const cfnDirectoryMixinProps: workspaces.CfnDirectoryMixinProps = {
//     activeDirectoryConfig: {
//       domainName: 'domainName',
//       serviceAccountSecretArn: 'serviceAccountSecretArn',
//     },
//     certificateBasedAuthProperties: {
//       certificateAuthorityArn: 'certificateAuthorityArn',
//       status: 'status',
//     },
//     enableSelfService: false,
//     endpointEncryptionMode: 'endpointEncryptionMode',
//     idcInstanceArn: 'idcInstanceArn',
//     ipGroupIds: ['ipGroupIds'],
//     microsoftEntraConfig: {
//       applicationConfigSecretArn: 'applicationConfigSecretArn',
//       tenantId: 'tenantId',
//     },
//     samlProperties: {
//       relayStateParameterName: 'relayStateParameterName',
//       status: 'status',
//       userAccessUrl: 'userAccessUrl',
//     },
//     selfservicePermissions: {
//       changeComputeType: 'changeComputeType',
//       increaseVolumeSize: 'increaseVolumeSize',
//       rebuildWorkspace: 'rebuildWorkspace',
//       restartWorkspace: 'restartWorkspace',
//       switchRunningMode: 'switchRunningMode',
//     },
//     streamingProperties: {
//       globalAccelerator: {
//         mode: 'mode',
//         preferredProtocol: 'preferredProtocol',
//       },
//       storageConnectors: [{
//         connectorType: 'connectorType',
//         status: 'status',
//       }],
//       streamingExperiencePreferredProtocol: 'streamingExperiencePreferredProtocol',
//       userSettings: [{
//         action: 'action',
//         maximumLength: 123,
//         permission: 'permission',
//       }],
//     },
//     subnetIds: ['subnetIds'],
//     tags: [{
//       key: 'key',
//       value: 'value',
//     }],
//     tenancy: 'tenancy',
//     userIdentityType: 'userIdentityType',
//     workspaceAccessProperties: {
//       accessEndpointConfig: {
//         accessEndpoints: [{
//           accessEndpointType: 'accessEndpointType',
//           vpcEndpointId: 'vpcEndpointId',
//         }],
//         internetFallbackProtocols: ['internetFallbackProtocols'],
//       },
//       deviceTypeAndroid: 'deviceTypeAndroid',
//       deviceTypeChromeOs: 'deviceTypeChromeOs',
//       deviceTypeIos: 'deviceTypeIos',
//       deviceTypeLinux: 'deviceTypeLinux',
//       deviceTypeOsx: 'deviceTypeOsx',
//       deviceTypeWeb: 'deviceTypeWeb',
//       deviceTypeWindows: 'deviceTypeWindows',
//       deviceTypeWorkSpacesThinClient: 'deviceTypeWorkSpacesThinClient',
//       deviceTypeZeroClient: 'deviceTypeZeroClient',
//     },
//     workspaceCreationProperties: {
//       customSecurityGroupId: 'customSecurityGroupId',
//       defaultOu: 'defaultOu',
//       enableInternetAccess: false,
//       enableMaintenanceMode: false,
//       instanceIamRoleArn: 'instanceIamRoleArn',
//       userEnabledAsLocalAdministrator: false,
//     },
//     workspaceDirectoryDescription: 'workspaceDirectoryDescription',
//     workspaceDirectoryName: 'workspaceDirectoryName',
//     workspaceType: 'workspaceType',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-workspaces-directory.html
//
type CfnDirectoryMixinProps struct {
	// Information about the Active Directory config.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-workspaces-directory.html#cfn-workspaces-directory-activedirectoryconfig
	//
	ActiveDirectoryConfig interface{} `field:"optional" json:"activeDirectoryConfig" yaml:"activeDirectoryConfig"`
	// Describes the properties of the certificate-based authentication you want to use with your WorkSpaces.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-workspaces-directory.html#cfn-workspaces-directory-certificatebasedauthproperties
	//
	CertificateBasedAuthProperties interface{} `field:"optional" json:"certificateBasedAuthProperties" yaml:"certificateBasedAuthProperties"`
	// Indicates whether self-service capabilities are enabled or disabled.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-workspaces-directory.html#cfn-workspaces-directory-enableselfservice
	//
	EnableSelfService interface{} `field:"optional" json:"enableSelfService" yaml:"enableSelfService"`
	// Endpoint encryption mode that allows you to configure the specified directory between Standard TLS and FIPS 140-2 validated mode.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-workspaces-directory.html#cfn-workspaces-directory-endpointencryptionmode
	//
	EndpointEncryptionMode *string `field:"optional" json:"endpointEncryptionMode" yaml:"endpointEncryptionMode"`
	// The Amazon Resource Name (ARN) of the identity center instance.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-workspaces-directory.html#cfn-workspaces-directory-idcinstancearn
	//
	IdcInstanceArn *string `field:"optional" json:"idcInstanceArn" yaml:"idcInstanceArn"`
	// The identifiers of the IP access control groups associated with the directory.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-workspaces-directory.html#cfn-workspaces-directory-ipgroupids
	//
	IpGroupIds *[]*string `field:"optional" json:"ipGroupIds" yaml:"ipGroupIds"`
	// Specifies the configurations of the Microsoft Entra.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-workspaces-directory.html#cfn-workspaces-directory-microsoftentraconfig
	//
	MicrosoftEntraConfig interface{} `field:"optional" json:"microsoftEntraConfig" yaml:"microsoftEntraConfig"`
	// Describes the enablement status, user access URL, and relay state parameter name that are used for configuring federation with an SAML 2.0 identity provider.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-workspaces-directory.html#cfn-workspaces-directory-samlproperties
	//
	SamlProperties interface{} `field:"optional" json:"samlProperties" yaml:"samlProperties"`
	// Describes the self-service permissions for a directory.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-workspaces-directory.html#cfn-workspaces-directory-selfservicepermissions
	//
	SelfservicePermissions interface{} `field:"optional" json:"selfservicePermissions" yaml:"selfservicePermissions"`
	// Describes the streaming properties.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-workspaces-directory.html#cfn-workspaces-directory-streamingproperties
	//
	StreamingProperties interface{} `field:"optional" json:"streamingProperties" yaml:"streamingProperties"`
	// The identifiers of the subnets for your virtual private cloud (VPC).
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-workspaces-directory.html#cfn-workspaces-directory-subnetids
	//
	SubnetIds *[]*string `field:"optional" json:"subnetIds" yaml:"subnetIds"`
	// The tags associated with the directory.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-workspaces-directory.html#cfn-workspaces-directory-tags
	//
	Tags *[]*awscdk.CfnTag `field:"optional" json:"tags" yaml:"tags"`
	// Indicates whether your WorkSpace directory is dedicated or shared.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-workspaces-directory.html#cfn-workspaces-directory-tenancy
	//
	Tenancy *string `field:"optional" json:"tenancy" yaml:"tenancy"`
	// The type of identity management the user is using.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-workspaces-directory.html#cfn-workspaces-directory-useridentitytype
	//
	UserIdentityType *string `field:"optional" json:"userIdentityType" yaml:"userIdentityType"`
	// The device types and operating systems that can be used to access a WorkSpace.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-workspaces-directory.html#cfn-workspaces-directory-workspaceaccessproperties
	//
	WorkspaceAccessProperties interface{} `field:"optional" json:"workspaceAccessProperties" yaml:"workspaceAccessProperties"`
	// The default values that are used to create WorkSpaces.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-workspaces-directory.html#cfn-workspaces-directory-workspacecreationproperties
	//
	WorkspaceCreationProperties interface{} `field:"optional" json:"workspaceCreationProperties" yaml:"workspaceCreationProperties"`
	// Description of the directory to register.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-workspaces-directory.html#cfn-workspaces-directory-workspacedirectorydescription
	//
	WorkspaceDirectoryDescription *string `field:"optional" json:"workspaceDirectoryDescription" yaml:"workspaceDirectoryDescription"`
	// The name of the directory to register.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-workspaces-directory.html#cfn-workspaces-directory-workspacedirectoryname
	//
	WorkspaceDirectoryName *string `field:"optional" json:"workspaceDirectoryName" yaml:"workspaceDirectoryName"`
	// Indicates whether the directory's WorkSpace type is personal or pools.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-workspaces-directory.html#cfn-workspaces-directory-workspacetype
	//
	WorkspaceType *string `field:"optional" json:"workspaceType" yaml:"workspaceType"`
}

