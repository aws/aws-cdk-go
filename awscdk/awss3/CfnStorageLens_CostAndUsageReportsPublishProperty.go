package awss3


// Settings for publishing Amazon S3 Storage Lens metrics to AWS Cost and Usage Reports.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   costAndUsageReportsPublishProperty := &CostAndUsageReportsPublishProperty{
//   	PrefixLevel: &CostAndUsageReportsPrefixLevelProperty{
//   		IsEnabled: jsii.Boolean(false),
//
//   		// the properties below are optional
//   		SelectionCriteria: &CostAndUsageReportsSelectionCriteriaProperty{
//   			MaxDepth: jsii.Number(123),
//   			MinDepth: jsii.Number(123),
//   		},
//   	},
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-s3-storagelens-costandusagereportspublish.html
//
type CfnStorageLens_CostAndUsageReportsPublishProperty struct {
	// Prefix-level settings for publishing Amazon S3 Storage Lens metrics to AWS Cost and Usage Reports.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-s3-storagelens-costandusagereportspublish.html#cfn-s3-storagelens-costandusagereportspublish-prefixlevel
	//
	PrefixLevel interface{} `field:"optional" json:"prefixLevel" yaml:"prefixLevel"`
}

