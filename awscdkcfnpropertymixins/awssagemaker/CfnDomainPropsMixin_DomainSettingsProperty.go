package awssagemaker


// A collection of settings that apply to the `SageMaker Domain` .
//
// These settings are specified through the `CreateDomain` API call.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_sagemaker as sagemaker } from '@aws-cdk/cfn-property-mixins';
//   const domainSettingsProperty: sagemaker.CfnDomainPropsMixin.DomainSettingsProperty = {
//     dockerSettings: {
//       enableDockerAccess: 'enableDockerAccess',
//       vpcOnlyTrustedAccounts: ['vpcOnlyTrustedAccounts'],
//     },
//     executionRoleIdentityConfig: 'executionRoleIdentityConfig',
//     ipAddressType: 'ipAddressType',
//     rStudioServerProDomainSettings: {
//       defaultResourceSpec: {
//         instanceType: 'instanceType',
//         lifecycleConfigArn: 'lifecycleConfigArn',
//         sageMakerImageArn: 'sageMakerImageArn',
//         sageMakerImageVersionArn: 'sageMakerImageVersionArn',
//         trainingPlanArn: 'trainingPlanArn',
//       },
//       domainExecutionRoleArn: 'domainExecutionRoleArn',
//       rStudioConnectUrl: 'rStudioConnectUrl',
//       rStudioPackageManagerUrl: 'rStudioPackageManagerUrl',
//     },
//     securityGroupIds: ['securityGroupIds'],
//     unifiedStudioSettings: {
//       domainAccountId: 'domainAccountId',
//       domainId: 'domainId',
//       domainRegion: 'domainRegion',
//       environmentId: 'environmentId',
//       projectId: 'projectId',
//       projectS3Path: 'projectS3Path',
//       studioWebPortalAccess: 'studioWebPortalAccess',
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-domain-domainsettings.html
//
type CfnDomainPropsMixin_DomainSettingsProperty struct {
	// A collection of settings that configure the domain's Docker interaction.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-domain-domainsettings.html#cfn-sagemaker-domain-domainsettings-dockersettings
	//
	DockerSettings interface{} `field:"optional" json:"dockerSettings" yaml:"dockerSettings"`
	// The configuration for attaching a SageMaker AI user profile name to the execution role as a [sts:SourceIdentity key](https://docs.aws.amazon.com/IAM/latest/UserGuide/id_credentials_temp_control-access_monitor.html) .
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-domain-domainsettings.html#cfn-sagemaker-domain-domainsettings-executionroleidentityconfig
	//
	ExecutionRoleIdentityConfig *string `field:"optional" json:"executionRoleIdentityConfig" yaml:"executionRoleIdentityConfig"`
	// The IP address type for the domain.
	//
	// Specify `ipv4` for IPv4-only connectivity or `dualstack` for both IPv4 and IPv6 connectivity. When you specify `dualstack` , the subnet must support IPv6 CIDR blocks. If not specified, defaults to `ipv4` .
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-domain-domainsettings.html#cfn-sagemaker-domain-domainsettings-ipaddresstype
	//
	IpAddressType *string `field:"optional" json:"ipAddressType" yaml:"ipAddressType"`
	// A collection of settings that configure the `RStudioServerPro` Domain-level app.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-domain-domainsettings.html#cfn-sagemaker-domain-domainsettings-rstudioserverprodomainsettings
	//
	RStudioServerProDomainSettings interface{} `field:"optional" json:"rStudioServerProDomainSettings" yaml:"rStudioServerProDomainSettings"`
	// The security groups for the Amazon Virtual Private Cloud that the `Domain` uses for communication between Domain-level apps and user apps.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-domain-domainsettings.html#cfn-sagemaker-domain-domainsettings-securitygroupids
	//
	SecurityGroupIds *[]*string `field:"optional" json:"securityGroupIds" yaml:"securityGroupIds"`
	// The settings that apply to an SageMaker AI domain when you use it in Amazon SageMaker Unified Studio.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-domain-domainsettings.html#cfn-sagemaker-domain-domainsettings-unifiedstudiosettings
	//
	UnifiedStudioSettings interface{} `field:"optional" json:"unifiedStudioSettings" yaml:"unifiedStudioSettings"`
}

