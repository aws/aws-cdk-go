package awssecurityagent


// The provider-specific input required to create the integration.
//
// Exactly one of the provider input objects must be specified.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_securityagent as securityagent } from '@aws-cdk/cfn-property-mixins';
//   const providerInputProperty: securityagent.CfnIntegrationPropsMixin.ProviderInputProperty = {
//     bitbucket: {
//       code: 'code',
//       installationId: 'installationId',
//       state: 'state',
//       workspace: 'workspace',
//     },
//     confluence: {
//       code: 'code',
//       installationId: 'installationId',
//       siteUrl: 'siteUrl',
//       state: 'state',
//     },
//     github: {
//       code: 'code',
//       installationId: 'installationId',
//       organizationName: 'organizationName',
//       state: 'state',
//       targetUrl: 'targetUrl',
//     },
//     gitlab: {
//       accessToken: 'accessToken',
//       groupId: 'groupId',
//       targetUrl: 'targetUrl',
//       tokenType: 'tokenType',
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-securityagent-integration-providerinput.html
//
type CfnIntegrationPropsMixin_ProviderInputProperty struct {
	// The input required to create a Bitbucket integration.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-securityagent-integration-providerinput.html#cfn-securityagent-integration-providerinput-bitbucket
	//
	Bitbucket interface{} `field:"optional" json:"bitbucket" yaml:"bitbucket"`
	// The input required to create a Confluence integration.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-securityagent-integration-providerinput.html#cfn-securityagent-integration-providerinput-confluence
	//
	Confluence interface{} `field:"optional" json:"confluence" yaml:"confluence"`
	// The input required to create a GitHub integration.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-securityagent-integration-providerinput.html#cfn-securityagent-integration-providerinput-github
	//
	Github interface{} `field:"optional" json:"github" yaml:"github"`
	// The input required to create a GitLab integration.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-securityagent-integration-providerinput.html#cfn-securityagent-integration-providerinput-gitlab
	//
	Gitlab interface{} `field:"optional" json:"gitlab" yaml:"gitlab"`
}

