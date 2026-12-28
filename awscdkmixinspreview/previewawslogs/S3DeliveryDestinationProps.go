package previewawslogs

import (
	"github.com/aws/aws-cdk-go/awscdk/v2/interfaces/interfacesawskms"
	"github.com/aws/aws-cdk-go/awscdk/v2/interfaces/interfacesawss3"
)

// Properties for S3 delivery destination.
//
// Example:
//   import "github.com/aws/aws-cdk-go/awscdk"
//   import logDestinations "github.com/aws/aws-cdk-go/awscdkmixinspreview"
//   import cloudfrontMixins "github.com/aws/aws-cdk-go/awscdkmixinspreview"
//
//   var origin IBucket
//
//
//   destinationAccount := "123456789012"
//   sourceAccount := "234567890123"
//   region := "us-east-1"
//
//   type destinationStack struct {
//   	Stack
//   }
//
//   func newDestinationStack(scope Construct, id *string, props StackProps) *destinationStack {
//   	this := &destinationStack{}
//   	cdk.NewStack_Override(this, scope, id, props)
//   	// Create destination bucket
//   	destBucket := s3.NewBucket(this, jsii.String("DeliveryBucket"))
//   	logDestinations.NewS3DeliveryDestination(this, jsii.String("Destination"), &S3DeliveryDestinationProps{
//   		Bucket: destBucket,
//   		SourceAccountId: sourceAccount,
//   	})
//   	return this
//   }
//
//   type sourceStack struct {
//   	Stack
//   }
//
//   func newSourceStack(scope Construct, id *string, props StackProps) *sourceStack {
//   	this := &sourceStack{}
//   	cdk.NewStack_Override(this, scope, id, props)
//   	// Create CloudFront distribution
//   	distribution := cloudfront.NewDistribution(this, jsii.String("Distribution"), &DistributionProps{
//   		DefaultBehavior: &BehaviorOptions{
//   			Origin: origins.S3BucketOrigin_WithOriginAccessControl(origin),
//   		},
//   	})
//
//   	destination := logs.CfnDeliveryDestination_FromDeliveryDestinationArn(this, jsii.String("Destination"), fmt.Sprintf("arn:aws:logs:%v:%v:delivery-destination:<name of delivery destination>", region, destinationAccount))
//
//   	distribution.With(cloudfrontMixins.CfnDistributionLogsMixin_CONNECTION_LOGS().ToDestination(destination))
//   	return this
//   }
//
//   app := awscdk.NewApp()
//
//   destStack := newDestinationStack(app, jsii.String("destination-stack"), &StackProps{
//   	Env: &Environment{
//   		Account: destinationAccount,
//   		Region: jsii.String(*Region),
//   	},
//   })
//
//   sourceStack := newSourceStack(app, jsii.String("source-stack"), &StackProps{
//   	Env: &Environment{
//   		Account: sourceAccount,
//   		Region: jsii.String(*Region),
//   	},
//   })
//
// Experimental.
type S3DeliveryDestinationProps struct {
	// The S3 bucket to deliver logs to.
	// Experimental.
	Bucket interfacesawss3.IBucketRef `field:"required" json:"bucket" yaml:"bucket"`
	// KMS key the bucket encrypts logs with.
	// Default: - the key is discovered from the bucket, if it has one.
	//
	// Experimental.
	EncryptionKey interfacesawskms.IKeyRef `field:"optional" json:"encryptionKey" yaml:"encryptionKey"`
	// Format of the logs that are sent to this delivery destination.
	// Experimental.
	OutputFormat *string `field:"optional" json:"outputFormat" yaml:"outputFormat"`
	// The permissions version ('V1' or 'V2') to be used for this delivery.
	//
	// Depending on the source of the logs, different permissions are required.
	// Default: S3LogsDeliveryPermissionsVersion.V2
	//
	// Experimental.
	PermissionsVersion S3LogsDeliveryPermissionsVersion `field:"optional" json:"permissionsVersion" yaml:"permissionsVersion"`
	// Optional account id for the account the delivery source is in for cross account Vended Logs Setting this will add permissions to the delivery destination that are required for cross account log delivery.
	// Experimental.
	SourceAccountId *string `field:"optional" json:"sourceAccountId" yaml:"sourceAccountId"`
}

