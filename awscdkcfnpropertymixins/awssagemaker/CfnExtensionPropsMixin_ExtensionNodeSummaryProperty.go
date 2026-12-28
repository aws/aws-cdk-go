package awssagemaker


// The number of cluster nodes that the extension applies to, and how many of them run the requested extension version.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_sagemaker as sagemaker } from '@aws-cdk/cfn-property-mixins';
//   const extensionNodeSummaryProperty: sagemaker.CfnExtensionPropsMixin.ExtensionNodeSummaryProperty = {
//     activeCount: 123,
//     totalCount: 123,
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-extension-extensionnodesummary.html
//
type CfnExtensionPropsMixin_ExtensionNodeSummaryProperty struct {
	// The number of cluster nodes that run the requested extension version.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-extension-extensionnodesummary.html#cfn-sagemaker-extension-extensionnodesummary-activecount
	//
	ActiveCount *float64 `field:"optional" json:"activeCount" yaml:"activeCount"`
	// The number of cluster nodes that the extension applies to.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-extension-extensionnodesummary.html#cfn-sagemaker-extension-extensionnodesummary-totalcount
	//
	TotalCount *float64 `field:"optional" json:"totalCount" yaml:"totalCount"`
}

