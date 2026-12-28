package awsdeadline


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   regionalJobAttachmentSettingProperty := &RegionalJobAttachmentSettingProperty{
//   	Region: jsii.String("region"),
//   	RootPrefix: jsii.String("rootPrefix"),
//   	S3BucketName: jsii.String("s3BucketName"),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-deadline-queue-regionaljobattachmentsetting.html
//
type CfnQueuePropsMixin_RegionalJobAttachmentSettingProperty struct {
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-deadline-queue-regionaljobattachmentsetting.html#cfn-deadline-queue-regionaljobattachmentsetting-region
	//
	Region *string `field:"optional" json:"region" yaml:"region"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-deadline-queue-regionaljobattachmentsetting.html#cfn-deadline-queue-regionaljobattachmentsetting-rootprefix
	//
	RootPrefix *string `field:"optional" json:"rootPrefix" yaml:"rootPrefix"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-deadline-queue-regionaljobattachmentsetting.html#cfn-deadline-queue-regionaljobattachmentsetting-s3bucketname
	//
	S3BucketName *string `field:"optional" json:"s3BucketName" yaml:"s3BucketName"`
}

