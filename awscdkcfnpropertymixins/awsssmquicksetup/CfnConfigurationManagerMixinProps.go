package awsssmquicksetup


// Properties for CfnConfigurationManagerPropsMixin.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_ssmquicksetup as ssmquicksetup } from '@aws-cdk/cfn-property-mixins';
//   const cfnConfigurationManagerMixinProps: ssmquicksetup.CfnConfigurationManagerMixinProps = {
//     configurationDefinitions: [{
//       id: 'id',
//       localDeploymentAdministrationRoleArn: 'localDeploymentAdministrationRoleArn',
//       localDeploymentExecutionRoleName: 'localDeploymentExecutionRoleName',
//       parameters: {
//         parametersKey: 'parameters',
//       },
//       type: 'type',
//       typeVersion: 'typeVersion',
//     }],
//     description: 'description',
//     name: 'name',
//     tags: {
//       tagsKey: 'tags',
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-ssmquicksetup-configurationmanager.html
//
type CfnConfigurationManagerMixinProps struct {
	// The definition of the Quick Setup configuration that the configuration manager deploys.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-ssmquicksetup-configurationmanager.html#cfn-ssmquicksetup-configurationmanager-configurationdefinitions
	//
	ConfigurationDefinitions interface{} `field:"optional" json:"configurationDefinitions" yaml:"configurationDefinitions"`
	// The description of the configuration.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-ssmquicksetup-configurationmanager.html#cfn-ssmquicksetup-configurationmanager-description
	//
	Description *string `field:"optional" json:"description" yaml:"description"`
	// The name of the configuration.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-ssmquicksetup-configurationmanager.html#cfn-ssmquicksetup-configurationmanager-name
	//
	Name *string `field:"optional" json:"name" yaml:"name"`
	// Key-value pairs of metadata to assign to the configuration manager.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-ssmquicksetup-configurationmanager.html#cfn-ssmquicksetup-configurationmanager-tags
	//
	Tags *map[string]*string `field:"optional" json:"tags" yaml:"tags"`
}

