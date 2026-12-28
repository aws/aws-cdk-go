package awssecurityagent

import (
	"github.com/aws/aws-cdk-go/awscdk/v2"
)

// Properties for CfnIntegrationPropsMixin.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_securityagent as securityagent } from '@aws-cdk/cfn-property-mixins';
//   const cfnIntegrationMixinProps: securityagent.CfnIntegrationMixinProps = {
//     displayName: 'displayName',
//     kmsKeyId: 'kmsKeyId',
//     privateConnectionName: 'privateConnectionName',
//     provider: 'provider',
//     providerInput: {
//       bitbucket: {
//         code: 'code',
//         installationId: 'installationId',
//         state: 'state',
//         workspace: 'workspace',
//       },
//       confluence: {
//         code: 'code',
//         installationId: 'installationId',
//         siteUrl: 'siteUrl',
//         state: 'state',
//       },
//       github: {
//         code: 'code',
//         installationId: 'installationId',
//         organizationName: 'organizationName',
//         state: 'state',
//         targetUrl: 'targetUrl',
//       },
//       gitlab: {
//         accessToken: 'accessToken',
//         groupId: 'groupId',
//         targetUrl: 'targetUrl',
//         tokenType: 'tokenType',
//       },
//     },
//     tags: [{
//       key: 'key',
//       value: 'value',
//     }],
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-securityagent-integration.html
//
type CfnIntegrationMixinProps struct {
	// The display name for the integration.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-securityagent-integration.html#cfn-securityagent-integration-displayname
	//
	DisplayName *string `field:"optional" json:"displayName" yaml:"displayName"`
	// The identifier of the AWS KMS key to use for encrypting data associated with the integration.
	//
	// Can be a key ID, key ARN, alias name, or alias ARN.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-securityagent-integration.html#cfn-securityagent-integration-kmskeyid
	//
	KmsKeyId *string `field:"optional" json:"kmsKeyId" yaml:"kmsKeyId"`
	// The name of an active private connection used to reach a self-hosted provider instance over private networking.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-securityagent-integration.html#cfn-securityagent-integration-privateconnectionname
	//
	PrivateConnectionName *string `field:"optional" json:"privateConnectionName" yaml:"privateConnectionName"`
	// The integration provider.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-securityagent-integration.html#cfn-securityagent-integration-provider
	//
	Provider *string `field:"optional" json:"provider" yaml:"provider"`
	// The provider-specific input required to create the integration.
	//
	// Exactly one of the provider input objects must be specified.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-securityagent-integration.html#cfn-securityagent-integration-providerinput
	//
	ProviderInput interface{} `field:"optional" json:"providerInput" yaml:"providerInput"`
	// The tags to associate with the integration.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-securityagent-integration.html#cfn-securityagent-integration-tags
	//
	Tags *[]*awscdk.CfnTag `field:"optional" json:"tags" yaml:"tags"`
}

