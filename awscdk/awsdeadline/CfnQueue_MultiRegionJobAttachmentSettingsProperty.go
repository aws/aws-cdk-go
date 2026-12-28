package awsdeadline


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   multiRegionJobAttachmentSettingsProperty := &MultiRegionJobAttachmentSettingsProperty{
//   	Regions: &[]interface{}{
//   		&RegionalJobAttachmentSettingProperty{
//   			Region: jsii.String("region"),
//   			RootPrefix: jsii.String("rootPrefix"),
//   			S3BucketName: jsii.String("s3BucketName"),
//   		},
//   	},
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-deadline-queue-multiregionjobattachmentsettings.html
//
type CfnQueue_MultiRegionJobAttachmentSettingsProperty struct {
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-deadline-queue-multiregionjobattachmentsettings.html#cfn-deadline-queue-multiregionjobattachmentsettings-regions
	//
	Regions interface{} `field:"required" json:"regions" yaml:"regions"`
}

