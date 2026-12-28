package awsquicksight


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const accessControlConfigurationProperty: quicksight.CfnKnowledgeBasePropsMixin.AccessControlConfigurationProperty = {
//     isAclEnabled: false,
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-knowledgebase-accesscontrolconfiguration.html
//
type CfnKnowledgeBasePropsMixin_AccessControlConfigurationProperty struct {
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-knowledgebase-accesscontrolconfiguration.html#cfn-quicksight-knowledgebase-accesscontrolconfiguration-isaclenabled
	//
	IsAclEnabled interface{} `field:"optional" json:"isAclEnabled" yaml:"isAclEnabled"`
}

