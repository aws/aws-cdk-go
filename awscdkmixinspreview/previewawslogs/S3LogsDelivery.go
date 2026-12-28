package previewawslogs

import (
	_init_ "github.com/aws/aws-cdk-go/awscdkmixinspreview/v2/jsii"
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"

	"github.com/aws/aws-cdk-go/awscdk/v2/interfaces/interfacesawss3"
	"github.com/aws/constructs-go/constructs/v10"
)

// Delivers vended logs to an S3 Bucket.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_logs as logs } from '@aws-cdk/mixins-preview';
//   import { aws_kms as interfaces_kms } from 'aws-cdk-lib/interfaces';
//   import { aws_s3 as interfaces_s3 } from 'aws-cdk-lib/interfaces';
//
//   declare const bucketRef: interfaces_s3.IBucketRef;
//   declare const keyRef: interfaces_kms.IKeyRef;
//   const s3LogsDelivery = new logs.S3LogsDelivery(bucketRef, /* all optional props */ {
//     encryptionKey: keyRef,
//     mandatoryFields: ['mandatoryFields'],
//     outputFormat: 'outputFormat',
//     permissionsVersion: logs.S3LogsDeliveryPermissionsVersion.V1,
//     providedFields: ['providedFields'],
//   });
//
// Experimental.
type S3LogsDelivery interface {
	ILogsDelivery
	// Binds S3 Bucket to a source resource for the purposes of log delivery and creates a delivery source, a delivery destination, and a connection between them.
	//
	// Note that delivery sources may be reused if one already exists for a source resource/log type pair.
	// Experimental.
	Bind(scope constructs.IConstruct, logType *string, sourceResourceArn *string) ILogsDeliveryConfig
}

// The jsii proxy struct for S3LogsDelivery
type jsiiProxy_S3LogsDelivery struct {
	jsiiProxy_ILogsDelivery
}

// Creates a new S3 Bucket delivery.
// Experimental.
func NewS3LogsDelivery(bucket interfacesawss3.IBucketRef, props *S3LogsDeliveryProps) S3LogsDelivery {
	_init_.Initialize()

	if err := validateNewS3LogsDeliveryParameters(bucket, props); err != nil {
		panic(err)
	}
	j := jsiiProxy_S3LogsDelivery{}

	_jsii_.Create(
		"@aws-cdk/mixins-preview.aws_logs.S3LogsDelivery",
		[]interface{}{bucket, props},
		&j,
	)

	return &j
}

// Creates a new S3 Bucket delivery.
// Experimental.
func NewS3LogsDelivery_Override(s S3LogsDelivery, bucket interfacesawss3.IBucketRef, props *S3LogsDeliveryProps) {
	_init_.Initialize()

	_jsii_.Create(
		"@aws-cdk/mixins-preview.aws_logs.S3LogsDelivery",
		[]interface{}{bucket, props},
		s,
	)
}

func (s *jsiiProxy_S3LogsDelivery) Bind(scope constructs.IConstruct, logType *string, sourceResourceArn *string) ILogsDeliveryConfig {
	if err := s.validateBindParameters(scope, logType, sourceResourceArn); err != nil {
		panic(err)
	}
	var returns ILogsDeliveryConfig

	_jsii_.Invoke(
		s,
		"bind",
		[]interface{}{scope, logType, sourceResourceArn},
		&returns,
	)

	return returns
}

