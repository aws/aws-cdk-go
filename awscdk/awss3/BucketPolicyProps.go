package awss3

import (
	"github.com/aws/aws-cdk-go/awscdk/v2"
	"github.com/aws/aws-cdk-go/awscdk/v2/awsiam"
)

// Example:
//   import cloudfrontMixins "github.com/aws/aws-cdk-go/awscdkmixinspreview"
//
//   // Create CloudFront distribution
//   var origin IBucket
//
//   distribution := cloudfront.NewDistribution(scope, jsii.String("Distribution"), &DistributionProps{
//   	DefaultBehavior: &BehaviorOptions{
//   		Origin: origins.S3BucketOrigin_WithOriginAccessControl(origin),
//   	},
//   })
//
//   // Create destination bucket
//   destBucket := s3.NewBucket(scope, jsii.String("DeliveryBucket"))
//   env := destBucket.env
//   // Add permissions to bucket to facilitate log delivery
//   bucketPolicy := s3.NewBucketPolicy(scope, jsii.String("DeliveryBucketPolicy"), &BucketPolicyProps{
//   	Bucket: destBucket,
//   	Document: iam.NewPolicyDocument(&PolicyDocumentProps{
//   		Statements: &[]PolicyStatement{
//   			iam.NewPolicyStatement(&PolicyStatementProps{
//   				Effect: iam.Effect_ALLOW,
//   				Principals: &[]IPrincipal{
//   					iam.NewServicePrincipal(jsii.String("delivery.logs.amazonaws.com")),
//   				},
//   				Actions: &[]*string{
//   					jsii.String("s3:PutObject"),
//   				},
//   				Resources: &[]*string{
//   					fmt.Sprintf("%v/AWSLogs/%v/*", destBucket.bucketArn, env.Account),
//   				},
//   				Conditions: map[string]interface{}{
//   					"StringEquals": map[string]interface{}{
//   						"s3:x-amz-acl": jsii.String("bucket-owner-full-control"),
//   						"aws:SourceAccount": env.*Account,
//   					},
//   					"ArnLike": map[string]*string{
//   						"aws:SourceArn": fmt.Sprintf("arn:aws:logs:%v:%v:delivery-source:*", env.region, env.*Account),
//   					},
//   				},
//   			}),
//   		},
//   	}),
//   })
//   // Create S3 delivery destination for logs
//   destination := logs.NewCfnDeliveryDestination(scope, jsii.String("Destination"), &CfnDeliveryDestinationProps{
//   	DestinationResourceArn: destBucket.bucketArn,
//   	Name: jsii.String("unique-destination-name"),
//   	DeliveryDestinationType: jsii.String("S3"),
//   })
//
//   distribution.With(cloudfrontMixins.CfnDistributionLogsMixin_CONNECTION_LOGS().ToDestination(destination))
//
type BucketPolicyProps struct {
	// The Amazon S3 bucket that the policy applies to.
	Bucket IBucket `field:"required" json:"bucket" yaml:"bucket"`
	// Policy document to apply to the bucket.
	// Default: - A new empty PolicyDocument will be created.
	//
	Document awsiam.PolicyDocument `field:"optional" json:"document" yaml:"document"`
	// Policy to apply when the policy is removed from this stack.
	// Default: - RemovalPolicy.DESTROY.
	//
	RemovalPolicy awscdk.RemovalPolicy `field:"optional" json:"removalPolicy" yaml:"removalPolicy"`
}

