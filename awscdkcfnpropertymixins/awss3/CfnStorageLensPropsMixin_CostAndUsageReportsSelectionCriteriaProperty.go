package awss3


// Selection criteria for the data that Amazon S3 Storage Lens publishes to AWS Cost and Usage Reports.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_s3 as s3 } from '@aws-cdk/cfn-property-mixins';
//   const costAndUsageReportsSelectionCriteriaProperty: s3.CfnStorageLensPropsMixin.CostAndUsageReportsSelectionCriteriaProperty = {
//     maxDepth: 123,
//     minDepth: 123,
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-s3-storagelens-costandusagereportsselectioncriteria.html
//
type CfnStorageLensPropsMixin_CostAndUsageReportsSelectionCriteriaProperty struct {
	// The maximum prefix depth to publish to AWS Cost and Usage Reports.
	//
	// You must specify MinDepth and MaxDepth together, or neither. If you specify neither, MaxDepth defaults to 3.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-s3-storagelens-costandusagereportsselectioncriteria.html#cfn-s3-storagelens-costandusagereportsselectioncriteria-maxdepth
	//
	MaxDepth *float64 `field:"optional" json:"maxDepth" yaml:"maxDepth"`
	// The minimum prefix depth to publish to AWS Cost and Usage Reports.
	//
	// You must specify MinDepth and MaxDepth together, or neither. If you specify neither, MinDepth defaults to 1.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-s3-storagelens-costandusagereportsselectioncriteria.html#cfn-s3-storagelens-costandusagereportsselectioncriteria-mindepth
	//
	MinDepth *float64 `field:"optional" json:"minDepth" yaml:"minDepth"`
}

