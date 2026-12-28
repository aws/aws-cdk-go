package awsdeadline


// The job attachment settings.
//
// These are the Amazon S3 bucket name and the Amazon S3 prefix.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   jobAttachmentSettingsProperty := &JobAttachmentSettingsProperty{
//   	MultiRegionSettings: &MultiRegionJobAttachmentSettingsProperty{
//   		Regions: &[]interface{}{
//   			&RegionalJobAttachmentSettingProperty{
//   				Region: jsii.String("region"),
//   				RootPrefix: jsii.String("rootPrefix"),
//   				S3BucketName: jsii.String("s3BucketName"),
//   			},
//   		},
//   	},
//   	RootPrefix: jsii.String("rootPrefix"),
//   	S3BucketName: jsii.String("s3BucketName"),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-deadline-queue-jobattachmentsettings.html
//
type CfnQueuePropsMixin_JobAttachmentSettingsProperty struct {
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-deadline-queue-jobattachmentsettings.html#cfn-deadline-queue-jobattachmentsettings-multiregionsettings
	//
	MultiRegionSettings interface{} `field:"optional" json:"multiRegionSettings" yaml:"multiRegionSettings"`
	// The root prefix.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-deadline-queue-jobattachmentsettings.html#cfn-deadline-queue-jobattachmentsettings-rootprefix
	//
	RootPrefix *string `field:"optional" json:"rootPrefix" yaml:"rootPrefix"`
	// The Amazon S3 bucket name.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-deadline-queue-jobattachmentsettings.html#cfn-deadline-queue-jobattachmentsettings-s3bucketname
	//
	S3BucketName *string `field:"optional" json:"s3BucketName" yaml:"s3BucketName"`
}

