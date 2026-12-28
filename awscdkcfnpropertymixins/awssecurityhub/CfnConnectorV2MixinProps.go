package awssecurityhub


// Properties for CfnConnectorV2PropsMixin.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_securityhub as securityhub } from '@aws-cdk/cfn-property-mixins';
//   const cfnConnectorV2MixinProps: securityhub.CfnConnectorV2MixinProps = {
//     description: 'description',
//     kmsKeyArn: 'kmsKeyArn',
//     name: 'name',
//     provider: {
//       azure: {
//         awsConfigConnectorArn: 'awsConfigConnectorArn',
//         azureRegions: ['azureRegions'],
//         scopeConfiguration: {
//           scopeType: 'scopeType',
//           scopeValues: ['scopeValues'],
//         },
//       },
//       gcp: {
//         awsConfigConnectorArn: 'awsConfigConnectorArn',
//         gcpRegions: ['gcpRegions'],
//         scopeConfiguration: {
//           scopeType: 'scopeType',
//           scopeValues: ['scopeValues'],
//         },
//       },
//       jiraCloud: {
//         projectKey: 'projectKey',
//       },
//       serviceNow: {
//         instanceName: 'instanceName',
//         secretArn: 'secretArn',
//       },
//     },
//     tags: {
//       tagsKey: 'tags',
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-securityhub-connectorv2.html
//
type CfnConnectorV2MixinProps struct {
	// The description of the connectorV2.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-securityhub-connectorv2.html#cfn-securityhub-connectorv2-description
	//
	Description *string `field:"optional" json:"description" yaml:"description"`
	// The Amazon Resource Name (ARN) of KMS key used to encrypt secrets for the connectorV2.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-securityhub-connectorv2.html#cfn-securityhub-connectorv2-kmskeyarn
	//
	KmsKeyArn *string `field:"optional" json:"kmsKeyArn" yaml:"kmsKeyArn"`
	// The unique name of the connectorV2.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-securityhub-connectorv2.html#cfn-securityhub-connectorv2-name
	//
	Name *string `field:"optional" json:"name" yaml:"name"`
	// The third-party provider detail for a service configuration.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-securityhub-connectorv2.html#cfn-securityhub-connectorv2-provider
	//
	Provider interface{} `field:"optional" json:"provider" yaml:"provider"`
	// The tags to add to the connectorV2 when you create.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-securityhub-connectorv2.html#cfn-securityhub-connectorv2-tags
	//
	Tags *map[string]*string `field:"optional" json:"tags" yaml:"tags"`
}

